# Usage Examples / Примери за Употреба

[English](#english) | [Български](#bulgarian)

---

<a name="english"></a>
## 🇬🇧 English

### Basic Examples

#### 1. Starting a Simple Session

```bash
$ ./gocode
🦙 GoCode Interactive Session
Model: qwen3 | Server: 127.0.0.1:11434
Type 'exit' to quit

You: Hello! Can you help me create a simple Python script?
Assistant: Of course! I'd be happy to help you create a Python script. What would you like the script to do?

You: Create a script that reads a CSV file and prints the first 5 rows
Assistant: I'll create a Python script that reads a CSV file and prints the first 5 rows.

🔧 Executed: create_file
✅ Created file: read_csv.py

The script has been created as 'read_csv.py'. It uses the pandas library to read CSV files and display the first 5 rows.
```

#### 2. Using Different Models

```bash
# Using Llama model
$ ./gocode --model llama3.2

# Using Gemma model with custom server
$ ./gocode --model gemma2:2b --host 192.168.1.100 --port 11434

# Using environment variables
$ export OLLAMA_MODEL=mistral
$ export OLLAMA_HOST=10.0.0.5
$ ./gocode
```

#### 3. File Operations

```bash
You: Create a README file for a new Node.js project
Assistant: I'll create a comprehensive README file for your Node.js project.

🔧 Executed: create_file
✅ Created file: README.md

You: Now create a basic package.json file
Assistant: I'll create a basic package.json file for your Node.js project.

🔧 Executed: create_file
✅ Created file: package.json
```

#### 4. Code Analysis

```bash
You: Can you read the main.go file and explain what it does?
Assistant: I'll read the main.go file and explain its functionality.

🔧 Executed: read_file

This is the main entry point for the GoCode application. It:
1. Sets up a CLI using Cobra framework
2. Configures connection to Ollama server
3. Manages an interactive chat session
4. Handles tool execution for file operations
```

#### 5. Search Operations

```bash
You: Search for all files containing "TODO" in the current directory
Assistant: I'll search for all files containing "TODO" in the current directory.

🔧 Executed: search_files
src/main.go:42: // TODO: Add error handling
src/utils.go:15: // TODO: Implement caching
tests/test_main.go:8: // TODO: Add more test cases
```

### Advanced Examples

#### 1. Building with Specific Model

```bash
# Build with Qwen model embedded
$ make build-qwen
Building with Qwen model...
✓ Built gocode-qwen

# Build with custom model
$ go build -ldflags "-X github.com/yourusername/gocode/config.BuildModel=codellama" -o gocode-codellama
```

#### 2. Development Workflow

```bash
# Run tests
$ make test
ok      github.com/yourusername/gocode/config   0.002s
ok      github.com/yourusername/gocode/tools    0.003s
ok      github.com/yourusername/gocode/ollama   0.001s

# Format code
$ make fmt

# Run linter
$ make lint
```

#### 3. Batch Operations

```bash
You: Create a basic web server structure with main.go, handlers.go, and middleware.go
Assistant: I'll create a basic web server structure with the three files you requested.

🔧 Executed: create_file
✅ Created file: main.go

🔧 Executed: create_file
✅ Created file: handlers.go

🔧 Executed: create_file
✅ Created file: middleware.go

I've created a basic web server structure with routing, handlers, and middleware.
```

---

<a name="bulgarian"></a>
## 🇧🇬 Български

### Основни Примери

#### 1. Стартиране на Проста Сесия

```bash
$ ./gocode
🦙 GoCode Interactive Session
Model: qwen3 | Server: 127.0.0.1:11434
Type 'exit' to quit

You: Здравей! Можеш ли да ми помогнеш да създам прост Python скрипт?
Assistant: Разбира се! Ще се радвам да ви помогна да създадете Python скрипт. Какво искате да прави скриптът?

You: Създай скрипт, който чете CSV файл и показва първите 5 реда
Assistant: Ще създам Python скрипт, който чете CSV файл и показва първите 5 реда.

🔧 Executed: create_file
✅ Created file: read_csv.py

Скриптът е създаден като 'read_csv.py'. Той използва pandas библиотеката за четене на CSV файлове и показване на първите 5 реда.
```

#### 2. Използване на Различни Модели

```bash
# Използване на Llama модел
$ ./gocode --model llama3.2

# Използване на Gemma модел с персонализиран сървър
$ ./gocode --model gemma2:2b --host 192.168.1.100 --port 11434

# Използване на променливи на средата
$ export OLLAMA_MODEL=mistral
$ export OLLAMA_HOST=10.0.0.5
$ ./gocode
```

#### 3. Файлови Операции

```bash
You: Създай README файл за нов Node.js проект
Assistant: Ще създам подробен README файл за вашия Node.js проект.

🔧 Executed: create_file
✅ Created file: README.md

You: Сега създай основен package.json файл
Assistant: Ще създам основен package.json файл за вашия Node.js проект.

🔧 Executed: create_file
✅ Created file: package.json
```

#### 4. Анализ на Код

```bash
You: Можеш ли да прочетеш main.go файла и да обясниш какво прави?
Assistant: Ще прочета main.go файла и ще обясня функционалността му.

🔧 Executed: read_file

Това е главната входна точка на приложението GoCode. То:
1. Настройва CLI използвайки Cobra framework
2. Конфигурира връзка към Ollama сървър
3. Управлява интерактивна чат сесия
4. Обработва изпълнение на инструменти за файлови операции
```

#### 5. Операции за Търсене

```bash
You: Търси всички файлове съдържащи "TODO" в текущата директория
Assistant: Ще търся всички файлове съдържащи "TODO" в текущата директория.

🔧 Executed: search_files
src/main.go:42: // TODO: Добави обработка на грешки
src/utils.go:15: // TODO: Имплементирай кеширане
tests/test_main.go:8: // TODO: Добави още тестови случаи
```

### Разширени Примери

#### 1. Компилиране със Специфичен Модел

```bash
# Компилиране с вграден Qwen модел
$ make build-qwen
Building with Qwen model...
✓ Built gocode-qwen

# Компилиране с персонализиран модел
$ go build -ldflags "-X github.com/yourusername/gocode/config.BuildModel=codellama" -o gocode-codellama
```

#### 2. Работен Процес за Разработка

```bash
# Стартиране на тестове
$ make test
ok      github.com/yourusername/gocode/config   0.002s
ok      github.com/yourusername/gocode/tools    0.003s
ok      github.com/yourusername/gocode/ollama   0.001s

# Форматиране на код
$ make fmt

# Стартиране на linter
$ make lint
```

#### 3. Пакетни Операции

```bash
You: Създай основна структура за уеб сървър с main.go, handlers.go и middleware.go
Assistant: Ще създам основна структура за уеб сървър с трите файла, които поискахте.

🔧 Executed: create_file
✅ Created file: main.go

🔧 Executed: create_file
✅ Created file: handlers.go

🔧 Executed: create_file
✅ Created file: middleware.go

Създадох основна структура за уеб сървър с routing, handlers и middleware.
```