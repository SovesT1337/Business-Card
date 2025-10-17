package main

import (
	"log"
	"os"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

type Project struct {
	Title string
	URL   string
}

type Contacts struct {
	Email    string
	Telegram string
	Phone    string
	LinkedIn string
}

type Content struct {
	Name       string
	GithubURL  string
	ResumeURL  string
	ResumePath string
	Projects   []Project
	Contacts   Contacts
	About      string
	Services   string
}

func getEnv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func buildContent() Content {
	// Minimal, configurable via env; replace defaults with your data
	projects := []Project{
		{Title: getEnv("PROJECT_1_TITLE", "Project One"), URL: getEnv("PROJECT_1_URL", "https://example.com/project-one")},
		{Title: getEnv("PROJECT_2_TITLE", "Project Two"), URL: getEnv("PROJECT_2_URL", "https://example.com/project-two")},
	}

	return Content{
		Name:       getEnv("PROFILE_NAME", "Ваше Имя"),
		GithubURL:  getEnv("GITHUB_URL", "https://github.com/yourname"),
		ResumeURL:  getEnv("RESUME_URL", "https://example.com/resume.pdf"),
		ResumePath: getEnv("RESUME_PATH", ""),
		Projects:   projects,
		Contacts: Contacts{
			Email:    getEnv("CONTACT_EMAIL", "your@email.com"),
			Telegram: getEnv("CONTACT_TELEGRAM", "@yourtelegram"),
			Phone:    getEnv("CONTACT_PHONE", "+1 234 567 890"),
			LinkedIn: getEnv("CONTACT_LINKEDIN", "https://www.linkedin.com/in/yourprofile"),
		},
		About:    getEnv("ABOUT_TEXT", "Backend‑разработчик на Go и Python. Проектирую масштабируемые сервисы, довожу до продакшена и поддерживаю. Английский B2."),
		Services: getEnv("SERVICES_TEXT", "Напишу TG бота любой сложности, для любых задач с душой и любовью. Цену обсудим после составления технического задания. Возможны последующее сопровождение бота и доработки."),
	}
}

const (
	cbMenu     = "menu"
	cbProjects = "projects"
	cbGithub   = "github"
	cbResume   = "resume"
	cbContacts = "contacts"
	cbAbout    = "about"
	cbServices = "services"
)

func main() {
	_ = godotenv.Load()
	botToken := os.Getenv("BOT_TOKEN")
	if strings.TrimSpace(botToken) == "" {
		log.Fatal("BOT_TOKEN is required")
	}

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = false
	log.Printf("Authorized on account %s", bot.Self.UserName)

	content := buildContent()

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			if update.Message.IsCommand() {
				switch update.Message.Command() {
				case "start":
					sendMenu(bot, update.Message.Chat.ID, content)
				default:
					sendMenu(bot, update.Message.Chat.ID, content)
				}
			}
			continue
		}

		if update.CallbackQuery != nil {
			_ = answerCallback(bot, update.CallbackQuery.ID)
			handleCallback(bot, update.CallbackQuery, content)
			continue
		}
	}
}

func answerCallback(bot *tgbotapi.BotAPI, callbackID string) error {
	_, err := bot.Request(tgbotapi.NewCallback(callbackID, ""))
	return err
}

func sendMenu(bot *tgbotapi.BotAPI, chatID int64, content Content) {
	msg := tgbotapi.NewMessage(chatID, renderMenuText(content))
	markup := mainMenuMarkup(content)
	msg.ReplyMarkup = markup
	msg.ParseMode = "HTML"
	msg.DisableWebPagePreview = true
	if _, err := bot.Send(msg); err != nil {
		log.Printf("sendMenu error: %v", err)
	}
}

func handleCallback(bot *tgbotapi.BotAPI, q *tgbotapi.CallbackQuery, content Content) {
	chatID := q.Message.Chat.ID
	msgID := q.Message.MessageID

	switch q.Data {
	case cbMenu:
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, renderMenuText(content), mainMenuMarkup(content))
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit menu error: %v", err)
		}
	case cbProjects:
		text := renderProjectsText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, sectionMarkupWithBack())
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit projects error: %v", err)
		}
	case cbGithub:
		text := renderGithubText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, githubSectionMarkup(content))
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit github error: %v", err)
		}
	case cbResume:
		text := renderResumeText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, resumeSectionMarkup(content))
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit resume error: %v", err)
		}
		if strings.TrimSpace(content.ResumePath) != "" {
			doc := tgbotapi.NewDocument(chatID, tgbotapi.FilePath(content.ResumePath))
			doc.Caption = "Резюме"
			doc.ParseMode = "HTML"
			if _, err := bot.Send(doc); err != nil {
				log.Printf("send resume document error: %v", err)
			}
		}
	case cbContacts:
		text := renderContactsText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, sectionMarkupWithBack())
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit contacts error: %v", err)
		}
	case cbAbout:
		text := renderAboutText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, sectionMarkupWithBack())
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit about error: %v", err)
		}
	case cbServices:
		text := renderServicesText(content)
		edit := tgbotapi.NewEditMessageTextAndMarkup(chatID, msgID, text, sectionMarkupWithBack())
		edit.ParseMode = "HTML"
		edit.DisableWebPagePreview = true
		if _, err := bot.Send(edit); err != nil {
			log.Printf("edit services error: %v", err)
		}
	default:
		// ignore unknown callbacks
	}
}

func mainMenuMarkup(content Content) tgbotapi.InlineKeyboardMarkup {
	row1 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📄 Резюме", cbResume),
	)
	row2 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("📦 Проекты", cbProjects),
	)
	row3 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("☎️ Контакты", cbContacts),
	)
	row4 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🔗 GitHub", cbGithub),
	)
	row5 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("👤 Обо мне", cbAbout),
	)
	row6 := tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("🛠️ Услуги", cbServices),
	)
	return tgbotapi.NewInlineKeyboardMarkup(row1, row2, row3)
}

func sectionMarkupWithBack() tgbotapi.InlineKeyboardMarkup {
	back := tgbotapi.NewInlineKeyboardButtonData("◀️ Назад", cbMenu)
	return tgbotapi.NewInlineKeyboardMarkup(tgbotapi.NewInlineKeyboardRow(back))
}

func githubSectionMarkup(content Content) tgbotapi.InlineKeyboardMarkup {
	open := tgbotapi.NewInlineKeyboardButtonURL("Открыть GitHub", content.GithubURL)
	back := tgbotapi.NewInlineKeyboardButtonData("Назад", cbMenu)
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(open),
		tgbotapi.NewInlineKeyboardRow(back),
	)
}

func resumeSectionMarkup(content Content) tgbotapi.InlineKeyboardMarkup {
	back := tgbotapi.NewInlineKeyboardButtonData("Назад", cbMenu)
	if strings.TrimSpace(content.ResumePath) == "" && strings.TrimSpace(content.ResumeURL) != "" {
		open := tgbotapi.NewInlineKeyboardButtonURL("Скачать резюме (PDF)", content.ResumeURL)
		return tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(open),
			tgbotapi.NewInlineKeyboardRow(back),
		)
	}
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(back),
	)
}

func renderMenuText(content Content) string {
	b := &strings.Builder{}
	b.WriteString("<b>💼 Визитка — ")
	b.WriteString(htmlEscape(content.Name))
	b.WriteString("</b>\n")
	b.WriteString("<i>Go/Python backend • Telegram-боты</i>\n\n")
	b.WriteString("Выберите раздел ниже.")
	return b.String()
}

func renderProjectsText(content Content) string {
	if len(content.Projects) == 0 {
		return "<b>📦 Проекты</b>\nПока пусто."
	}
	b := &strings.Builder{}
	b.WriteString("<b>📦 Готовые проекты</b>\n")
	for i, p := range content.Projects {
		b.WriteString("\n• ")
		b.WriteString(makeLink(p.Title, p.URL))
		if i < len(content.Projects)-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func renderGithubText(content Content) string {
	return "<b>🔗 GitHub</b>\n" + makeLink("Открыть профиль", content.GithubURL)
}

func renderResumeText(content Content) string {
	if strings.TrimSpace(content.ResumePath) != "" {
		return "<b>📄 Резюме</b>\nФайл отправлен сообщением ниже."
	}
	// Fallback to URL when local path is not set
	return "<b>📄 Резюме</b>\nНажмите кнопку ниже, чтобы открыть PDF.\n" + makeLink("Открыть резюме", content.ResumeURL)
}

func renderAboutText(content Content) string {
	b := &strings.Builder{}
	b.WriteString("<b>👤 Обо мне</b>\n")
	b.WriteString("<i>")
	b.WriteString(htmlEscape(content.About))
	b.WriteString("</i>")
	return b.String()
}

func renderServicesText(content Content) string {
	b := &strings.Builder{}
	b.WriteString("<b>🛠️ Услуги</b>\n")
	b.WriteString(htmlEscape(content.Services))
	return b.String()
}

func renderContactsText(content Content) string {
	b := &strings.Builder{}
	b.WriteString("<b>☎️ Контакты</b>\n")
	if content.Contacts.Email != "" {
		b.WriteString("Email: ")
		b.WriteString(makeLink(content.Contacts.Email, "mailto:"+content.Contacts.Email))
		b.WriteString("\n")
	}
	if content.Contacts.Telegram != "" {
		handle := strings.TrimPrefix(content.Contacts.Telegram, "@")
		b.WriteString("Telegram: ")
		b.WriteString(makeLink("@"+handle, "https://t.me/"+handle))
		b.WriteString("\n")
	}
	if content.Contacts.Phone != "" {
		clean := strings.ReplaceAll(content.Contacts.Phone, " ", "")
		b.WriteString("Телефон: ")
		b.WriteString(makeLink(content.Contacts.Phone, "tel:"+clean))
		b.WriteString("\n")
	}
	if content.Contacts.LinkedIn != "" {
		b.WriteString("LinkedIn: ")
		b.WriteString(makeLink("Профиль", content.Contacts.LinkedIn))
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// Minimal HTML escaper for Telegram HTML parse mode
func htmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
	)
	return r.Replace(s)
}

// makeLink builds a safe HTML link for Telegram HTML mode
func makeLink(text, url string) string {
	return "<a href=\"" + htmlEscape(url) + "\">" + htmlEscape(text) + "</a>"
}

// Ensure process keeps running even if Telegram has intermittent errors
func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	// Avoid noisy timestamps conflict with hosting logs; keep defaults minimal
	_ = time.Now()
}
