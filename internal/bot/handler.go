package bot

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"audio-to-opus-bot/internal/config"
	"audio-to-opus-bot/internal/converter"
	"audio-to-opus-bot/internal/downloader"
	"audio-to-opus-bot/internal/temp"
)

const maxTelegramDocumentBytes int64 = 50 * 1024 * 1024

type Handler struct {
	api       *tgbotapi.BotAPI
	cfg       config.Config
	pending   *PendingStore
	converter *converter.Converter
	httpDL    *downloader.HTTPDownloader
	youtubeDL *downloader.YouTubeDownloader
	tempMgr   *temp.Manager
	semaphore chan struct{}
	logger    *slog.Logger
}

func NewHandler(
	api *tgbotapi.BotAPI,
	cfg config.Config,
	logger *slog.Logger,
) *Handler {
	return &Handler{
		api:       api,
		cfg:       cfg,
		pending:   NewPendingStore(cfg.PendingJobTTL),
		converter: converter.NewConverter(cfg.FfmpegTimeout),
		httpDL:    downloader.NewHTTPDownloader(cfg.DownloadTimeout),
		youtubeDL: downloader.NewYouTubeDownloader(cfg.DownloadTimeout),
		tempMgr:   temp.NewManager(cfg.TempDir),
		semaphore: make(chan struct{}, cfg.MaxConcurrentJobs),
		logger:    logger,
	}
}

func (h *Handler) Stop() {
	h.pending.Stop()
}

func (h *Handler) HandleUpdate(update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		h.handleCallback(update.CallbackQuery)
		return
	}
	if update.Message == nil {
		return
	}
	if update.Message.IsCommand() {
		h.handleCommand(update.Message)
		return
	}
	if update.Message.Text != "" {
		h.handleURL(update.Message)
	}
}

func (h *Handler) handleCommand(msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		text := "Send a direct audio URL or YouTube link.\n\n" +
			"I will convert it to Opus with one of three presets:\n" +
			"• Speech 24 kbps\n" +
			"• Speech 32 kbps\n" +
			"• Music 96 kbps"
		h.sendText(msg.Chat.ID, text)
	default:
		h.sendText(msg.Chat.ID, "Unknown command. Send /start for help.")
	}
}

func (h *Handler) handleURL(msg *tgbotapi.Message) {
	rawURL := strings.TrimSpace(msg.Text)
	if _, err := downloader.Classify(rawURL); err != nil {
		h.sendText(msg.Chat.ID, "Invalid link. Send an http(s) audio URL or YouTube link.")
		return
	}

	job, err := h.pending.Save(msg.Chat.ID, rawURL)
	if err != nil {
		h.logger.Error("failed to save pending job", "error", err)
		h.sendText(msg.Chat.ID, "Could not prepare conversion. Try again.")
		return
	}

	reply := tgbotapi.NewMessage(msg.Chat.ID, "Choose an Opus preset:")
	reply.ReplyMarkup = PresetKeyboard(job.ID)
	if _, err := h.api.Send(reply); err != nil {
		h.logger.Error("failed to send preset keyboard", "error", err)
	}
}

func (h *Handler) handleCallback(query *tgbotapi.CallbackQuery) {
	answer := tgbotapi.NewCallback(query.ID, "")
	if _, err := h.api.Request(answer); err != nil {
		h.logger.Error("failed to answer callback", "error", err)
	}

	jobID, presetID, err := parseCallbackData(query.Data)
	if err != nil {
		h.sendText(query.Message.Chat.ID, "This preset selection expired. Send the link again.")
		return
	}

	job, ok := h.pending.Get(jobID)
	if !ok {
		h.sendText(query.Message.Chat.ID, "This conversion request expired. Send the link again.")
		return
	}
	if job.ChatID != query.Message.Chat.ID {
		h.sendText(query.Message.Chat.ID, "This preset selection is not valid for your chat.")
		return
	}

	preset, err := converter.GetPreset(presetID)
	if err != nil {
		h.sendText(query.Message.Chat.ID, "Unknown preset. Send the link again.")
		return
	}

	h.pending.Delete(jobID)
	h.sendText(query.Message.Chat.ID, fmt.Sprintf("Converting with %s…", preset.Label))

	go h.processConversion(query.Message.Chat.ID, job.URL, preset)
}

func (h *Handler) processConversion(chatID int64, rawURL string, preset converter.Preset) {
	h.semaphore <- struct{}{}
	defer func() { <-h.semaphore }()

	jobDir, err := h.tempMgr.CreateJobDir()
	if err != nil {
		h.logger.Error("failed to create temp dir", "error", err)
		h.sendText(chatID, "Could not start conversion. Try again later.")
		return
	}
	defer temp.RemoveAll(jobDir)

	ctx := context.Background()

	download, err := h.downloadSource(ctx, rawURL, jobDir)
	if err != nil {
		h.logger.Error("download failed", "url", rawURL, "error", err)
		h.sendText(chatID, fmt.Sprintf("Download failed: %s", userFacingError(err)))
		return
	}

	outputPath, err := h.converter.ToOpus(ctx, download.Path, jobDir, preset)
	if err != nil {
		h.logger.Error("conversion failed", "error", err)
		h.sendText(chatID, fmt.Sprintf("Conversion failed: %s", userFacingError(err)))
		return
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		h.logger.Error("failed to stat output", "error", err)
		h.sendText(chatID, "Conversion finished but the output file is missing.")
		return
	}
	if info.Size() > maxTelegramDocumentBytes {
		h.sendText(chatID, "Converted file is larger than Telegram's 50 MB document limit.")
		return
	}

	outputName := downloader.OutputOpusName(download.OriginalName)

	file, err := os.Open(outputPath)
	if err != nil {
		h.logger.Error("failed to open output", "error", err)
		h.sendText(chatID, "Conversion finished but the output file could not be read.")
		return
	}
	defer file.Close()

	doc := tgbotapi.NewDocument(chatID, tgbotapi.FileReader{
		Name:   outputName,
		Reader: file,
	})
	doc.Caption = fmt.Sprintf("Opus (%s)", preset.Label)

	if _, err := h.api.Send(doc); err != nil {
		h.logger.Error("failed to send document", "error", err)
		h.sendText(chatID, "Conversion succeeded but sending the file failed.")
	}
}

func (h *Handler) downloadSource(ctx context.Context, rawURL, jobDir string) (downloader.Result, error) {
	urlType, err := downloader.Classify(rawURL)
	if err != nil {
		return downloader.Result{}, err
	}

	switch urlType {
	case downloader.URLTypeYouTube:
		return h.youtubeDL.Download(ctx, rawURL, jobDir)
	default:
		return h.httpDL.Download(ctx, rawURL, jobDir)
	}
}

func (h *Handler) sendText(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := h.api.Send(msg); err != nil {
		h.logger.Error("failed to send message", "error", err, "chat_id", chatID)
	}
}

func parseCallbackData(data string) (string, converter.PresetID, error) {
	parts := strings.Split(data, ":")
	if len(parts) != 3 || parts[0] != "c" {
		return "", "", fmt.Errorf("invalid callback data")
	}

	presetID, err := converter.ParsePresetID(parts[2])
	if err != nil {
		return "", "", err
	}

	return parts[1], presetID, nil
}

func userFacingError(err error) string {
	msg := err.Error()
	if len(msg) > 500 {
		return msg[:500] + "…"
	}
	return msg
}
