## Telegram бот-визитка (Go)

Минимальный бот на Go с инлайн-клавиатурой. Вся навигация через EditMessage:
- **Резюме**: кнопка открывает PDF-ссылку
- **Проекты**: список ссылок
- **GitHub**: кнопка для перехода на профиль
- **Контакты**: e-mail, Telegram, телефон, LinkedIn
- **Обо мне**: краткое описание
- **Услуги**: оффер по разработке

### Быстрый старт
1. Установите Go 1.22+
2. Создайте бота у `@BotFather` и получите `BOT_TOKEN`.
3. Создайте файл `.env` (см. `env.example`) или экспортируйте переменные в shell.
4. Запуск:

```bash
cd /home/sovest/business_card
go build -o bot_card
BOT_TOKEN=xxx PROFILE_NAME="Ваше Имя" GITHUB_URL=https://github.com/you RESUME_URL=https://example.com/resume.pdf \
CONTACT_EMAIL=you@example.com CONTACT_TELEGRAM=@you CONTACT_PHONE="+7 999 000 00 00" CONTACT_LINKEDIN=https://linkedin.com/in/you \
PROJECT_1_TITLE="Проект 1" PROJECT_1_URL=https://example.com/p1 PROJECT_2_TITLE="Проект 2" PROJECT_2_URL=https://example.com/p2 \
RESUME_PATH="/home/sovest/business_card/Резюме Python-Golang.pdf" \
ABOUT_TEXT="Backend‑разработчик на Go и Python..." \
SERVICES_TEXT="Напишу TG бота любой сложности..." \
./bot_card
```

### Переменные окружения
- `BOT_TOKEN` — токен бота (обязателен)
- `PROFILE_NAME`, `GITHUB_URL`, `RESUME_URL`
- `RESUME_PATH` — путь к локальному PDF. Если задан, бот пришлёт файл как документ; `RESUME_URL` используется как запасной вариант.
- `PROJECT_1_TITLE`, `PROJECT_1_URL`, `PROJECT_2_TITLE`, `PROJECT_2_URL`

### .env
Скопируйте `env.example` в `.env` и заполните нужные поля. Пример:

```
BOT_TOKEN=123:ABC
PROFILE_NAME=Темирхан Санджиев
GITHUB_URL=https://github.com/SovesT1337
RESUME_PATH=/home/sovest/business_card/Резюме Python-Golang.pdf
ABOUT_TEXT=Backend‑разработчик на Go и Python...
SERVICES_TEXT=Напишу TG бота любой сложности...
```