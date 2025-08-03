# Architecture Overview / Архитектурен Преглед

[English](#english) | [Български](#bulgarian)

---

<a name="english"></a>
## 🇬🇧 English

### System Architecture

GoCode follows a modular architecture pattern with clear separation of concerns:

```
┌─────────────────┐
│   CLI (main)    │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
┌───▼───┐ ┌──▼────┐
│Config │ │ Tools │
└───┬───┘ └───┬───┘
    │         │
    └────┬────┘
         │
    ┌────▼─────┐
    │  Ollama  │
    │  Client  │
    └────┬─────┘
         │
    ┌────▼─────┐
    │  Ollama  │
    │  Server  │
    └──────────┘
```

### Core Components

#### 1. Main Module (`main.go`)
- Entry point for the application
- Command-line interface using Cobra
- Interactive session management
- Message history handling

#### 2. Configuration Module (`config/`)
- Environment variable management
- Build-time configuration
- Runtime configuration override
- Default values and validation

#### 3. Tools Module (`tools/`)
- Tool definitions and schemas
- Tool execution logic
- Safety validations
- Result formatting

#### 4. Ollama Client (`ollama/`)
- HTTP client for Ollama API
- Request/response handling
- Connection health checks
- Error management

### Data Flow

1. **User Input** → CLI captures user input
2. **Message Building** → Input formatted as Ollama message
3. **Tool Injection** → Available tools added to request
4. **API Call** → Request sent to Ollama server
5. **Response Processing** → Handle text response and tool calls
6. **Tool Execution** → Execute requested tools safely
7. **Result Display** → Show results to user

### Configuration Hierarchy

1. **Build-time Configuration** (highest priority)
   - Set via `-ldflags` during compilation
   - Embedded in binary

2. **Environment Variables**
   - `OLLAMA_HOST`, `OLLAMA_PORT`, `OLLAMA_MODEL`
   - Loaded at startup

3. **Command-line Flags**
   - `--host`, `--port`, `--model`
   - Override all other settings

### Security Considerations

- Tool execution is restricted to whitelisted commands
- File operations require explicit paths
- No arbitrary code execution
- Input validation at multiple levels

---

<a name="bulgarian"></a>
## 🇧🇬 Български

### Системна Архитектура

GoCode следва модулен архитектурен модел с ясно разделение на отговорностите:

```
┌─────────────────┐
│   CLI (main)    │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
┌───▼───┐ ┌──▼────┐
│Config │ │ Tools │
└───┬───┘ └───┬───┘
    │         │
    └────┬────┘
         │
    ┌────▼─────┐
    │  Ollama  │
    │  Client  │
    └────┬─────┘
         │
    ┌────▼─────┐
    │  Ollama  │
    │  Server  │
    └──────────┘
```

### Основни Компоненти

#### 1. Главен Модул (`main.go`)
- Входна точка на приложението
- Команден интерфейс използващ Cobra
- Управление на интерактивна сесия
- Обработка на история на съобщенията

#### 2. Конфигурационен Модул (`config/`)
- Управление на променливи на средата
- Конфигурация по време на компилация
- Презаписване на конфигурация по време на изпълнение
- Стойности по подразбиране и валидация

#### 3. Модул за Инструменти (`tools/`)
- Дефиниции и схеми на инструменти
- Логика за изпълнение на инструменти
- Валидации за безопасност
- Форматиране на резултати

#### 4. Ollama Клиент (`ollama/`)
- HTTP клиент за Ollama API
- Обработка на заявки/отговори
- Проверки за здравето на връзката
- Управление на грешки

### Поток на Данните

1. **Потребителски Вход** → CLI прихваща потребителския вход
2. **Изграждане на Съобщение** → Входът се форматира като Ollama съобщение
3. **Инжектиране на Инструменти** → Наличните инструменти се добавят към заявката
4. **API Извикване** → Заявката се изпраща към Ollama сървъра
5. **Обработка на Отговор** → Обработка на текстов отговор и извиквания на инструменти
6. **Изпълнение на Инструменти** → Безопасно изпълнение на заявените инструменти
7. **Показване на Резултати** → Показване на резултатите на потребителя

### Йерархия на Конфигурацията

1. **Конфигурация по Време на Компилация** (най-висок приоритет)
   - Задава се чрез `-ldflags` по време на компилация
   - Вградена в бинарния файл

2. **Променливи на Средата**
   - `OLLAMA_HOST`, `OLLAMA_PORT`, `OLLAMA_MODEL`
   - Зареждат се при стартиране

3. **Флагове от Командния Ред**
   - `--host`, `--port`, `--model`
   - Презаписват всички други настройки

### Съображения за Сигурност

- Изпълнението на инструменти е ограничено до предварително одобрени команди
- Файловите операции изискват изрични пътища
- Няма произволно изпълнение на код
- Валидация на входа на множество нива