# GoCode - AI Coding Assistant / AI Асистент за Програмиране / AI Помощник по Программированию

[English](#english) | [Български](#bulgarian) | [Русский](#russian)

---

<a name="english"></a>
## 🇬🇧 English

A modular Go-based CLI tool for interacting with Ollama models, featuring tool calling capabilities and configurable model selection.

### Features

- 🎯 Modular architecture with separate packages for config, tools, and Ollama client
- 🔧 Built-in tools: create_file, run_command, read_file, edit_file, search_files
- 🚀 Model selection at compile-time or runtime
- 🌐 Configurable host and port for Ollama server
- 🎨 Colored terminal output
- ⚡ Fast and lightweight

### Installation

```bash
# Clone the repository
git clone https://github.com/katehonz/gocode.git
cd gocode

# Install dependencies
go mod download

# Build with default model (qwen3-coder:latest)
make build

# Or build with specific model
make build MODEL=llama3.2
```

### Build Options

#### Model-specific builds

```bash
# Build with different models
make build-qwen     # Builds gocode-qwen with Qwen model
make build-llama    # Builds gocode-llama with Llama model
make build-gemma    # Builds gocode-gemma with Gemma model
make build-mistral  # Builds gocode-mistral with Mistral model
make build-phi      # Builds gocode-phi with Phi model

# Build all model variants
make build-all
```

#### Custom build with model selection

```bash
# Build with custom model at compile time
go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=your-model" -o gocode
```

### Usage

#### Basic usage

```bash
# Run with default settings
./gocode

# Run with custom host and port
./gocode --host 192.168.1.100 --port 11434

# Run with different model (overrides compile-time model)
./gocode --model llama3.2

# Enable debug mode
./gocode --debug

# For large models (increase timeout)
./gocode --timeout 600 --model qwen3-coder:latest
```

#### Environment variables

```bash
# Set Ollama host (default: 127.0.0.1)
export OLLAMA_HOST=192.168.1.100

# Set Ollama port (default: 11434)
export OLLAMA_PORT=11434

# Set model (default: qwen3)
export OLLAMA_MODEL=llama3.2

# Enable debug mode
export DEBUG=true

# Set timeout for large models (in seconds)
export OLLAMA_TIMEOUT=600

./gocode
```

#### Using Makefile

```bash
# Run with environment variables
make run OLLAMA_HOST=192.168.1.100 OLLAMA_PORT=11434
```

### Available Tools

When using models that support function calling, GoCode provides these tools:

1. **create_file** - Create new files with content
2. **run_command** - Execute safe shell commands (ls, pwd, echo, cat, grep, find, go, make, git)
3. **read_file** - Read file contents
4. **edit_file** - Edit files by replacing content
5. **search_files** - Search files using grep

*Note: Tools are only available with compatible models (see Model Compatibility below)*

### Project Structure

```
gocode/
├── main.go              # Main entry point
├── config/
│   └── config.go        # Configuration management
├── ollama/
│   └── client.go        # Ollama API client
├── tools/
│   └── tools.go         # Tool definitions and execution
├── go.mod               # Go module file
├── go.sum               # Go dependencies
├── Makefile             # Build automation
└── README.md            # This file
```

### Development

```bash
# Format code
make fmt

# Run tests
make test

# Clean build artifacts
make clean

# Install golangci-lint and run linting
make lint
```

### Safety

The tool includes safety checks for command execution. Only whitelisted commands are allowed:
- ls, pwd, echo, cat, grep, find
- go, make, git

### Model Compatibility

GoCode automatically detects whether a model supports function calling (tools):

#### ✅ Models with Tools Support
- `llama3.2` (all variants: 1b, 3b, latest)
- `qwen2.5-coder` 
- `mistral` (latest)

#### ❌ Models without Tools Support
- `qwen3-coder:latest` (chat only)
- Most older models

When using models without tools support, GoCode works as a standard chat interface.

### Requirements

- Go 1.21 or higher
- Ollama running locally or remotely
- Any Ollama-compatible model

### Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### License

MIT License - see LICENSE file for details

---

<a name="bulgarian"></a>
## 🇧🇬 Български

Модулен CLI инструмент базиран на Go за взаимодействие с Ollama модели, с възможност за извикване на инструменти и конфигурируем избор на модел.

### Характеристики

- 🎯 Модулна архитектура с отделни пакети за конфигурация, инструменти и Ollama клиент
- 🔧 Вградени инструменти: create_file, run_command, read_file, edit_file, search_files
- 🚀 Избор на модел по време на компилация или изпълнение
- 🌐 Конфигурируеми хост и порт за Ollama сървър
- 🎨 Цветен терминален изход
- ⚡ Бърз и лек

### Инсталация

```bash
# Клонирайте хранилището
git clone https://github.com/katehonz/gocode.git
cd gocode

# Инсталирайте зависимостите
go mod download

# Компилирайте с модел по подразбиране (qwen3)
make build

# Или компилирайте със специфичен модел
make build MODEL=llama3.2
```

### Опции за компилация

#### Компилация със специфичен модел

```bash
# Компилирайте с различни модели
make build-qwen     # Създава gocode-qwen с Qwen модел
make build-llama    # Създава gocode-llama с Llama модел
make build-gemma    # Създава gocode-gemma с Gemma модел
make build-mistral  # Създава gocode-mistral с Mistral модел
make build-phi      # Създава gocode-phi с Phi модел

# Компилирайте всички варианти
make build-all
```

#### Персонализирана компилация с избор на модел

```bash
# Компилирайте с персонализиран модел по време на компилация
go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=your-model" -o gocode
```

### Употреба

#### Основна употреба

```bash
# Стартирайте с настройки по подразбиране
./gocode

# Стартирайте с персонализирани хост и порт
./gocode --host 192.168.1.100 --port 11434

# Стартирайте с различен модел (презаписва модела от компилацията)
./gocode --model llama3.2

# Активирайте режим за отстраняване на грешки
./gocode --debug
```

#### Променливи на средата

```bash
# Задайте Ollama хост (по подразбиране: 127.0.0.1)
export OLLAMA_HOST=192.168.1.100

# Задайте Ollama порт (по подразбиране: 11434)
export OLLAMA_PORT=11434

# Задайте модел (по подразбиране: qwen3)
export OLLAMA_MODEL=llama3.2

# Активирайте режим за отстраняване на грешки
export DEBUG=true

./gocode
```

#### Използване на Makefile

```bash
# Стартирайте с променливи на средата
make run OLLAMA_HOST=192.168.1.100 OLLAMA_PORT=11434
```

### Налични инструменти

1. **create_file** - Създаване на нови файлове със съдържание
2. **run_command** - Изпълнение на безопасни shell команди (ls, pwd, echo, cat, grep, find, go, make, git)
3. **read_file** - Четене на съдържание на файлове
4. **edit_file** - Редактиране на файлове чрез замяна на съдържание
5. **search_files** - Търсене на файлове с grep

### Структура на проекта

```
gocode/
├── main.go              # Основна входна точка
├── config/
│   └── config.go        # Управление на конфигурацията
├── ollama/
│   └── client.go        # Ollama API клиент
├── tools/
│   └── tools.go         # Дефиниции и изпълнение на инструменти
├── go.mod               # Go модулен файл
├── go.sum               # Go зависимости
├── Makefile             # Автоматизация на компилацията
└── README.md            # Този файл
```

### Разработка

```bash
# Форматиране на кода
make fmt

# Стартиране на тестове
make test

# Почистване на артефактите от компилацията
make clean

# Инсталиране на golangci-lint и стартиране на проверка
make lint
```

### Безопасност

Инструментът включва проверки за безопасност при изпълнение на команди. Разрешени са само предварително одобрени команди:
- ls, pwd, echo, cat, grep, find
- go, make, git

### Изисквания

- Go 1.21 или по-висока версия
- Ollama стартирана локално или отдалечено
- Модел, който поддържа извикване на инструменти (напр. qwen3, llama3.2)

### Принос към проекта

1. Форкнете хранилището
2. Създайте вашия feature branch (`git checkout -b feature/amazing-feature`)
3. Комитнете вашите промени (`git commit -m 'Добавяне на невероятна функционалност'`)
4. Пушнете към branch-а (`git push origin feature/amazing-feature`)
5. Отворете Pull Request

### Съвместимост с модели

GoCode автоматично разпознава дали модел поддържа извикване на функции (инструменти):

#### ✅ Модели с поддръжка на инструменти
- `llama3.2` (всички варианти: 1b, 3b, latest)
- `qwen2.5-coder`
- `mistral` (latest)

#### ❌ Модели без поддръжка на инструменти
- `qwen3-coder:latest` (само чат)
- Повечето стари модели

При използване на модели без поддръжка на инструменти, GoCode работи като стандартен чат интерфейс.

### Лиценз

MIT Лиценз - вижте LICENSE файла за подробности

---

<a name="russian"></a>
## 🇷🇺 Русский

Модульный CLI-инструмент на основе Go для взаимодействия с моделями Ollama, с возможностью вызова инструментов и настраиваемым выбором модели.

### Возможности

- 🎯 Модульная архитектура с отдельными пакетами для конфигурации, инструментов и Ollama клиента
- 🔧 Встроенные инструменты: create_file, run_command, read_file, edit_file, search_files
- 🚀 Выбор модели во время компиляции или выполнения
- 🌐 Настраиваемые хост и порт для сервера Ollama
- 🎨 Цветной вывод в терминале
- ⚡ Быстрый и легкий

### Установка

```bash
# Клонируйте репозиторий
git clone https://github.com/katehonz/gocode.git
cd gocode

# Установите зависимости
go mod download

# Соберите с моделью по умолчанию (qwen3-coder:latest)
make build

# Или соберите с конкретной моделью
make build MODEL=llama3.2
```

### Опции сборки

#### Сборка с конкретной моделью

```bash
# Соберите с разными моделями
make build-qwen     # Создает gocode-qwen с моделью Qwen
make build-llama    # Создает gocode-llama с моделью Llama
make build-gemma    # Создает gocode-gemma с моделью Gemma
make build-mistral  # Создает gocode-mistral с моделью Mistral
make build-phi      # Создает gocode-phi с моделью Phi

# Соберите все варианты
make build-all
```

#### Пользовательская сборка с выбором модели

```bash
# Соберите с пользовательской моделью во время компиляции
go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=your-model" -o gocode
```

### Использование

#### Базовое использование

```bash
# Запустите с настройками по умолчанию
./gocode

# Запустите с пользовательскими хостом и портом
./gocode --host 192.168.1.100 --port 11434

# Запустите с другой моделью (переопределяет модель компиляции)
./gocode --model llama3.2

# Включите режим отладки
./gocode --debug

# Для больших моделей (увеличьте тайм-аут)
./gocode --timeout 600 --model qwen3-coder:latest
```

#### Переменные окружения

```bash
# Установите хост Ollama (по умолчанию: 127.0.0.1)
export OLLAMA_HOST=192.168.1.100

# Установите порт Ollama (по умолчанию: 11434)
export OLLAMA_PORT=11434

# Установите модель (по умолчанию: qwen3-coder:latest)
export OLLAMA_MODEL=llama3.2

# Включите режим отладки
export DEBUG=true

# Установите тайм-аут для больших моделей (в секундах)
export OLLAMA_TIMEOUT=600

./gocode
```

#### Использование Makefile

```bash
# Запустите с переменными окружения
make run OLLAMA_HOST=192.168.1.100 OLLAMA_PORT=11434
```

### Доступные инструменты

При использовании моделей, поддерживающих вызов функций, GoCode предоставляет следующие инструменты:

1. **create_file** - Создание новых файлов с содержимым
2. **run_command** - Выполнение безопасных shell команд (ls, pwd, echo, cat, grep, find, go, make, git)
3. **read_file** - Чтение содержимого файлов
4. **edit_file** - Редактирование файлов путем замены содержимого
5. **search_files** - Поиск файлов с помощью grep

*Примечание: Инструменты доступны только с совместимыми моделями (см. Совместимость моделей ниже)*

### Структура проекта

```
gocode/
├── main.go              # Основная точка входа
├── config/
│   └── config.go        # Управление конфигурацией
├── ollama/
│   └── client.go        # Ollama API клиент
├── tools/
│   └── tools.go         # Определения и выполнение инструментов
├── go.mod               # Файл модуля Go
├── go.sum               # Зависимости Go
├── Makefile             # Автоматизация сборки
└── README.md            # Этот файл
```

### Разработка

```bash
# Форматирование кода
make fmt

# Запуск тестов
make test

# Очистка артефактов сборки
make clean

# Установка golangci-lint и запуск проверки
make lint
```

### Безопасность

Инструмент включает проверки безопасности для выполнения команд. Разрешены только команды из белого списка:
- ls, pwd, echo, cat, grep, find
- go, make, git

### Совместимость моделей

GoCode автоматически определяет, поддерживает ли модель вызов функций (инструменты):

#### ✅ Модели с поддержкой инструментов
- `llama3.2` (все варианты: 1b, 3b, latest)
- `qwen2.5-coder`
- `mistral` (latest)

#### ❌ Модели без поддержки инструментов
- `qwen3-coder:latest` (только чат)
- Большинство старых моделей

При использовании моделей без поддержки инструментов, GoCode работает как стандартный чат-интерфейс.

### Требования

- Go 1.21 или выше
- Ollama, запущенная локально или удаленно
- Любая совместимая с Ollama модель

### Участие в проекте

1. Сделайте форк репозитория
2. Создайте ветку для вашей функции (`git checkout -b feature/amazing-feature`)
3. Зафиксируйте ваши изменения (`git commit -m 'Добавить потрясающую функцию'`)
4. Отправьте в ветку (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

### Лицензия

MIT Лицензия - смотрите файл LICENSE для подробностей