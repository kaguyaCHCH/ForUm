# JSON Templates Integration - Руководство по интеграции

## Обзор

Этот проект теперь поддерживает JSON шаблоны в дополнение к традиционным HTML шаблонам. JSON шаблоны предоставляют структурированный способ работы с данными и могут быть легко интегрированы в API.

## Что было добавлено

### 1. Новые файлы

- `utils/json_template.go` - система загрузки и рендеринга JSON шаблонов
- `internal/handler/template_handler.go` - API endpoints для работы с JSON шаблонами
- `internal/handler/enhanced_page_handler.go` - расширенные обработчики с поддержкой JSON
- `docs/JSON_TEMPLATES.md` - подробная документация по JSON шаблонам
- `test_json_templates.go` - тестовый скрипт для проверки интеграции

### 2. JSON версии всех HTML шаблонов

Все HTML шаблоны в папке `templates/` теперь имеют JSON версии:
- `layout.json`
- `home_page.json`
- `login_page.json`
- `register_page.json`
- `post_page.json`
- `board_page.json`
- `boards_list_page.json`
- `boards_search_page.json`
- `club_detail.json`
- `club_form.json`
- `clubs.json`
- `create_post_page.json`
- `messages_page.json`
- `notifications_page.json`
- `profile_page.json`
- `search_page.json`
- `settings_page.json`

### 3. Новые API endpoints

#### Управление шаблонами
- `GET /api/templates` - список всех шаблонов
- `GET /api/templates/{name}` - получить JSON шаблон
- `POST /api/templates/{name}/render` - рендер шаблона с данными
- `GET /api/templates/{name}/html` - получить HTML версию
- `GET /api/templates/{name}/preview` - предварительный просмотр

#### JSON версии страниц
- `GET /api/home` - главная страница (JSON)
- `GET /api/boards` - список досок (JSON)
- `GET /api/board/{slug}` - страница доски (JSON)
- `GET /api/post/{id}` - страница поста (JSON)
- `GET /api/profile` - профиль пользователя (JSON)
- `GET /api/create-post` - создание поста (JSON)
- `GET /api/search` - поиск (JSON)

## Как запустить

### 1. Запуск сервера

```bash
go run main.go
# или
go run cmd/forum/main.go
# или
go run mainstart.go
```

### 2. Тестирование JSON шаблонов

```bash
go run test_json_templates.go
```

### 3. Тестирование API endpoints

```bash
# Получить список шаблонов
curl http://localhost:8080/api/templates

# Получить JSON шаблон
curl http://localhost:8080/api/templates/home_page

# Получить данные главной страницы
curl http://localhost:8080/api/home

# Получить данные с JSON шаблоном
curl http://localhost:8080/api/home?template=json

# Рендер шаблона с данными
curl -X POST http://localhost:8080/api/templates/home_page/render \
  -H "Content-Type: application/json" \
  -d '{"Posts": [{"ID": 1, "Title": "Test", "Content": "Test content"}]}'

# Получить HTML версию
curl http://localhost:8080/api/templates/home_page/html
```

## Структура JSON шаблонов

JSON шаблоны имеют следующую структуру:

```json
{
  "template_definitions": {
    "title": "Заголовок страницы",
    "content": {
      "h1": "Основной заголовок",
      "p": "Текст параграфа"
    }
  },
  "doctype": "html",
  "html": {
    "head": { ... },
    "body": { ... }
  },
  "scripts": {
    "type": "text/javascript",
    "content": "console.log('Hello World');"
  }
}
```

## Использование в коде

### Загрузка JSON шаблона

```go
import "forum1/utils"

template, err := utils.LoadJSONTemplate("home_page")
if err != nil {
    // обработка ошибки
}
```

### Рендер с данными

```go
data := map[string]interface{}{
    "Posts": posts,
    "Boards": boards,
}
result, err := utils.RenderJSONTemplate("home_page", data)
```

### Конвертация в HTML

```go
html, err := utils.JsonTemplateLoader.ConvertJSONToHTML(result)
```

## Преимущества JSON шаблонов

1. **Структурированность** - четкая иерархия элементов
2. **Программная генерация** - легко создавать и модифицировать
3. **API интеграция** - естественная работа с JSON API
4. **Валидация** - можно валидировать структуру
5. **Кэширование** - легко кэшировать и сериализовать
6. **Междуязыковая совместимость** - работают с любыми языками

## Совместимость

- Все существующие HTML endpoints продолжают работать
- JSON шаблоны работают параллельно с HTML шаблонами
- Можно использовать оба подхода одновременно
- API endpoints поддерживают параметр `?template=json`

## Планы развития

1. **Кэширование** - добавление кэширования шаблонов
2. **Валидация** - JSON Schema для валидации шаблонов
3. **Hot reload** - перезагрузка шаблонов без перезапуска
4. **Визуальный редактор** - GUI для редактирования шаблонов
5. **Версионирование** - управление версиями шаблонов

## Устранение неполадок

### Ошибка "Template not found"
- Убедитесь, что JSON файл существует в папке `templates/`
- Проверьте правильность имени шаблона

### Ошибка "Template rendering failed"
- Проверьте структуру данных, передаваемых в шаблон
- Убедитесь, что все необходимые поля присутствуют

### Ошибка "HTML conversion failed"
- Проверьте корректность JSON структуры шаблона
- Убедитесь, что все HTML элементы правильно структурированы

## Поддержка

Для вопросов и предложений по JSON шаблонам создавайте issues в репозитории или обращайтесь к разработчикам.
