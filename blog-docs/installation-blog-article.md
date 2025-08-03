# Как да инсталирате GoCode AI асистент в Linux: Пълно ръководство

*От идеята до реализацията - вашия собствен AI помощник за програмиране в терминала*

## Въведение

В света на модерното програмиране AI асистентите стават все по-важни за ежедневната работа на разработчиците. GoCode е мощен, лек и модулен CLI инструмент, който ви позволява да работите с различни AI модели директно от терминала, предоставяйки ви достъп до интелигентни инструменти за програмиране.

## Защо GoCode?

### 🎯 **Модулна архитектура**
GoCode е построен с отделни пакети за конфигурация, инструменти и Ollama клиент, което прави системата гъвкава и лесна за разширяване.

### 🔧 **Богат набор от инструменти**
- `create_file` - Създаване на файлове
- `run_command` - Изпълнение на безопасни команди
- `read_file` - Четене на файлове
- `edit_file` - Редактиране на съдържание
- `search_files` - Търсене в проекти

### 🚀 **Гъвкав избор на модели**
Поддържа различни AI модели като Qwen, Llama, Mistral, Gemma и Phi - можете да избирате по време на компилация или runtime.

### ⚡ **Бърз и ефективен**
Написан на Go, GoCode е изключително бърз и използва минимално системни ресурси.

## Стъпка по стъпка инсталация

### Стъпка 1: Подготовка на системата

Първо, нека подготвим нашата Debian/Ubuntu система:

```bash
# Обновяване на пакетите
sudo apt update && sudo apt upgrade -y

# Инсталиране на Go (ако не е инсталиран)
sudo apt install golang-go git curl -y

# Проверка на версията
go version  # Трябва да е 1.21+
```

### Стъпка 2: Инсталиране на Ollama

Ollama е ключовият компонент, който позволява локално изпълнение на AI модели:

```bash
# Инсталиране на Ollama
curl -fsSL https://ollama.com/install.sh | sh

# Стартиране като системен сервис
sudo systemctl start ollama
sudo systemctl enable ollama

# Проверка на статуса
sudo systemctl status ollama
```

### Стъпка 3: Изтегляне и компилиране на GoCode

```bash
# Клониране на репозиторията
git clone https://github.com/katehonz/gocode.git
cd gocode

# Инсталиране на Go зависимости
go mod download

# Компилиране с модел по подразбиране
make build
```

### Стъпка 4: Инсталиране в системата

За глобален достъп, инсталираме GoCode в `/usr/local/bin`:

```bash
# Копиране на изпълнимия файл
sudo cp gocode /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# Проверка на инсталацията
ai --help
```

### Стъпка 5: Настройка на PATH и псевдоними

За по-удобно използване:

```bash
# Добавяне на удобен псевдоним
echo 'alias ai="/usr/local/bin/gocode"' >> ~/.bashrc

# Конфигуриране на променливи
cat << 'EOF' >> ~/.bashrc
# GoCode AI Assistant Configuration
export OLLAMA_HOST=127.0.0.1
export OLLAMA_PORT=11434
export OLLAMA_MODEL=qwen2.5-coder
export OLLAMA_TIMEOUT=300
EOF

# Презареждане на конфигурацията
source ~/.bashrc
```

### Стъпка 6: Изтегляне на AI модели

```bash
# Изтегляне на препоръчани модели
ollama pull qwen2.5-coder    # Отличен за програмиране
ollama pull llama3.2         # Универсален модел
ollama pull mistral          # Бърз и ефективен

# Проверка на наличните модели
ollama list
```

## Специализирани компилации

GoCode предлага възможност за компилиране с различни модели:

```bash
# Компилиране за различни модели
make build-qwen     # gocode-qwen с Qwen модел
make build-llama    # gocode-llama с Llama модел
make build-gemma    # gocode-gemma с Gemma модел
make build-mistral  # gocode-mistral с Mistral модел
make build-phi      # gocode-phi с Phi модел

# Компилиране на всички варианти наведнъж
make build-all

# Инсталиране на специфичен вариант
sudo cp gocode-llama /usr/local/bin/ai-llama
sudo chmod +x /usr/local/bin/ai-llama
```

## Първи стъпки с GoCode

### Основно използване

```bash
# Стартиране с настройки по подразбиране
ai

# Стартиране със специфичен модел
ai --model llama3.2

# Дебъг режим за отстраняване на проблеми
ai --debug
```

### Примери за използване

```bash
# Създаване на нов Python файл
ai "create a simple calculator in Python"

# Анализ на съществуващ код
ai "analyze this Go code and suggest improvements"

# Помощ с Git команди
ai "show me how to revert last commit"

# Обяснение на грешки
ai "explain this error message: undefined reference to main"
```

## Съвместимост с модели

### ✅ Модели с пълна поддръжка на инструменти:
- **llama3.2** (всички варианти: 1b, 3b, latest)
- **qwen2.5-coder** - най-препоръчвания за програмиране
- **mistral** (latest) - бърз и ефективен

### ❌ Модели без поддръжка на инструменти:
- **qwen3-coder:latest** - работи само като чат
- По-стари модели - ограничена функционалност

## Продвинати настройки

### Работа с отдалечен Ollama сървър

```bash
# Конфигуриране за отдалечен сървър
export OLLAMA_HOST=192.168.1.100
export OLLAMA_PORT=11434

# Или директно при стартиране
ai --host 192.168.1.100 --port 11434
```

### Оптимизация за големи модели

```bash
# Увеличаване на timeout за големи модели
ai --timeout 600 --model qwen3-coder:latest

# Или чрез променлива на средата
export OLLAMA_TIMEOUT=600
```

### Автоматизация с Makefile

```bash
# Стартиране с предварително настроени параметри
make run OLLAMA_HOST=localhost OLLAMA_PORT=11434

# Форматиране на кода
make fmt

# Тестване
make test

# Проверка за грешки
make lint
```

## Отстраняване на проблеми

### Често срещани проблеми:

**Проблем**: GoCode не може да се свърже с Ollama
```bash
# Решение: Проверка на Ollama статус
sudo systemctl status ollama
netstat -tlnp | grep 11434
```

**Проблем**: Модел не поддържа инструменти
```bash
# Решение: Използване на съвместим модел
ai --model qwen2.5-coder  # Вместо qwen3-coder:latest
```

**Проблем**: Бавна производителност
```bash
# Решение: Увеличаване на timeout
ai --timeout 300 --model your-model
```

## Сигурност и ограничения

GoCode включва вградени мерки за сигурност:

- **Whitelist система**: Само одобрени команди се изпълняват
- **Безопасни команди**: ls, pwd, echo, cat, grep, find, go, make, git
- **Изолация**: Инструментите работят в контролирана среда

## Заключение

GoCode представлява мощно решение за интеграция на AI асистент в ежедневната работа на разработчика. С лесната инсталация, богатия набор от функции и гъвкавите опции за конфигуриране, той може значително да повиши продуктивността ви.

Ключовите предимства:
- ✅ Бързо и лесно инсталиране
- ✅ Поддръжка на множество AI модели
- ✅ Богат набор от инструменти за програмиране
- ✅ Високо ниво на сигурност
- ✅ Отлична производителност

### Полезни ресурси

- **GitHub репозитория**: [https://github.com/katehonz/gocode](https://github.com/katehonz/gocode)
- **Ollama документация**: [https://ollama.com/docs](https://ollama.com/docs)
- **Go documentation**: [https://golang.org/doc](https://golang.org/doc)

### Следващи стъпки

1. Експериментирайте с различни модели
2. Интегрирайте GoCode в вашия workflow
3. Допринесете за развитието на проекта
4. Споделете опита си с общността

*Започнете днес и трансформирайте начина, по който програмирате с AI асистента GoCode!*

---

**Забележка**: Този ръководство покрива инсталацията за Debian/Ubuntu системи. За други Linux дистрибуции може да са необходими леки адаптации на командите.