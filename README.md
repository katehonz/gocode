# GoCode - AI Coding Assistant / AI Асистент за Програмиране

[English](#english) | [Български](#bulgarian)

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

# Build with default model (qwen3)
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

./gocode
```

#### Using Makefile

```bash
# Run with environment variables
make run OLLAMA_HOST=192.168.1.100 OLLAMA_PORT=11434
```

### Available Tools

1. **create_file** - Create new files with content
2. **run_command** - Execute safe shell commands (ls, pwd, echo, cat, grep, find, go, make, git)
3. **read_file** - Read file contents
4. **edit_file** - Edit files by replacing content
5. **search_files** - Search files using grep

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

### Requirements

- Go 1.21 or higher
- Ollama running locally or remotely
- A model that supports tool calling (e.g., qwen3, llama3.2)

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

### Лиценз

MIT Лиценз - вижте LICENSE файла за подробности