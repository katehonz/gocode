# GoCode Installation Guide for Debian/Ubuntu

## Системни изисквания / System Requirements

### Debian/Ubuntu Prerequisites
```bash
# Обновяване на системата / Update system
sudo apt update && sudo apt upgrade -y

# Инсталиране на Go (ако не е инсталиран) / Install Go (if not installed)
sudo apt install golang-go -y

# Проверка на версията на Go / Check Go version
go version  # Необходимо е Go 1.21 или по-висока версия / Go 1.21+ required

# Инсталиране на Git (ако не е инсталиран) / Install Git (if not installed)
sudo apt install git -y

# Инсталиране на Ollama / Install Ollama
curl -fsSL https://ollama.com/install.sh | sh
```

## Инсталиране на GoCode / GoCode Installation

### Метод 1: Автоматично инсталиране в /bin (препоръчително)
### Method 1: Automatic Installation to /bin (Recommended)

```bash
# Клониране на репозиторията / Clone repository
git clone https://github.com/katehonz/gocode.git
cd gocode

# Инсталиране на зависимостите / Install dependencies
go mod download

# Компилиране и инсталиране в /usr/local/bin / Compile and install to /usr/local/bin
sudo make install-system

# Или ръчно компилиране и копиране / Or manual compilation and copy
make build
sudo cp gocode /usr/local/bin/ai
sudo chmod +x /usr/local/bin/ai

# Проверка на инсталацията / Verify installation
ai --help
```

### Метод 2: Локална инсталация в $HOME/bin
### Method 2: Local Installation to $HOME/bin

```bash
# Създаване на директория bin в home / Create bin directory in home
mkdir -p ~/bin

# Клониране и компилиране / Clone and compile
git clone https://github.com/katehonz/gocode.git
cd gocode
go mod download
make build

# Копиране в локалната bin директория / Copy to local bin directory
cp gocode ~/bin/ai

# Добавяне на ~/bin към PATH (ако не е добавено) / Add ~/bin to PATH (if not added)
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# Проверка на инсталацията / Verify installation
ai --help
```

### Метод 3: Компилиране на различни модели
### Method 3: Compile Different Models

```bash
# Компилиране с различни модели / Compile with different models
make build-qwen     # Създава ai-qwen
make build-llama    # Създава ai-llama  
make build-gemma    # Създава ai-gemma
make build-mistral  # Създава ai-mistral
make build-phi      # Създава ai-phi

# Инсталиране на конкретен модел / Install specific model
sudo cp gocode-llama /usr/local/bin/ai-llama
sudo chmod +x /usr/local/bin/ai-llama

# Или инсталиране на всички / Or install all variants
sudo cp gocode-* /usr/local/bin/
sudo chmod +x /usr/local/bin/gocode-*
```

## Настройка на PATH / PATH Configuration

### За всички потребители / For All Users
```bash
# Добавяне в системния PATH / Add to system PATH
echo 'export PATH="/usr/local/bin:$PATH"' | sudo tee -a /etc/profile

# Или създаване на симлинк / Or create symlink
sudo ln -sf /usr/local/bin/gocode /usr/local/bin/ai
```

### За текущия потребител / For Current User
```bash
# Добавяне в .bashrc / Add to .bashrc
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
echo 'alias ai="$HOME/bin/gocode"' >> ~/.bashrc

# Рестартиране на bash / Restart bash
source ~/.bashrc
```

## Настройка на Ollama / Ollama Setup

### Стартиране на Ollama сервис / Start Ollama Service
```bash
# Стартиране на Ollama / Start Ollama
sudo systemctl start ollama
sudo systemctl enable ollama

# Проверка на статуса / Check status
sudo systemctl status ollama
```

### Изтегляне на модели / Download Models
```bash
# Изтегляне на препоръчвани модели / Download recommended models
ollama pull qwen2.5-coder
ollama pull llama3.2
ollama pull mistral

# Тестване на модел / Test model
ollama run qwen2.5-coder "Hello, write a simple Python function"
```

## Конфигуриране на GoCode / GoCode Configuration

### Променливи на средата / Environment Variables
```bash
# Създаване на конфигурационен файл / Create configuration file
cat << 'EOF' >> ~/.bashrc
# GoCode/AI Assistant Configuration
export OLLAMA_HOST=127.0.0.1
export OLLAMA_PORT=11434
export OLLAMA_MODEL=qwen2.5-coder
export OLLAMA_TIMEOUT=300
export DEBUG=false
EOF

# Прилагане на промените / Apply changes
source ~/.bashrc
```

### Системна конфигурация / System Configuration
```bash
# За всички потребители / For all users
sudo tee /etc/environment << 'EOF'
OLLAMA_HOST=127.0.0.1
OLLAMA_PORT=11434
OLLAMA_MODEL=qwen2.5-coder
EOF
```

## Проверка на инсталацията / Installation Verification

### Тестове за функционалност / Functionality Tests
```bash
# Основен тест / Basic test
ai --help

# Тест с модел / Test with model
ai --model qwen2.5-coder

# Тест на инструментите / Test tools functionality
ai "create a simple hello.py file"

# Тест на различни модели / Test different models
ai --model llama3.2 "explain what you can do"
```

### Отстраняване на проблеми / Troubleshooting
```bash
# Проверка на Go версията / Check Go version
go version

# Проверка на Ollama / Check Ollama
ollama list
ollama ps

# Проверка на PATH / Check PATH
echo $PATH
which ai

# Проверка на порт 11434 / Check port 11434
netstat -tlnp | grep 11434
# или / or
ss -tlnp | grep 11434

# Дебъг режим / Debug mode
ai --debug --model qwen2.5-coder
```

## Продвинути опции / Advanced Options

### Автостартиране / Autostart
```bash
# Създаване на systemd сервис за GoCode / Create systemd service for GoCode
sudo tee /etc/systemd/system/gocode.service << 'EOF'
[Unit]
Description=GoCode AI Assistant
After=ollama.service
Requires=ollama.service

[Service]
Type=simple
User=ai
WorkingDirectory=/home/ai
ExecStart=/usr/local/bin/ai --daemon
Restart=always

[Install]
WantedBy=multi-user.target
EOF

# Активиране на сервиса / Enable service
sudo systemctl enable gocode.service
sudo systemctl start gocode.service
```

### Обновяване / Updates
```bash
# Обновяване на GoCode / Update GoCode
cd gocode
git pull origin main
make build
sudo cp gocode /usr/local/bin/ai

# Обновяване на модели / Update models
ollama pull qwen2.5-coder
ollama pull llama3.2
```

### Премахване / Uninstallation
```bash
# Спиране на сервисите / Stop services
sudo systemctl stop gocode.service ollama.service
sudo systemctl disable gocode.service

# Премахване на файлове / Remove files
sudo rm -f /usr/local/bin/ai /usr/local/bin/gocode*
rm -rf ~/gocode ~/bin/gocode*

# Почистване на конфигурация / Clean configuration
sed -i '/GoCode/d' ~/.bashrc
sed -i '/OLLAMA/d' ~/.bashrc
```

## Полезни команди / Useful Commands

```bash
# Бързо стартиране / Quick start
ai

# Със специфичен модел / With specific model  
ai --model llama3.2

# С отдалечен Ollama сървър / With remote Ollama server
ai --host 192.168.1.100 --port 11434

# Дебъг режим / Debug mode
ai --debug

# С timeout за големи модели / With timeout for large models
ai --timeout 600 --model qwen3-coder:latest

# Показване на помощ / Show help
ai --help
```

---

## Бележки за сигурност / Security Notes

- GoCode изпълнява само предварително одобрени команди
- Препоръчва се използване на firewall за Ollama порт 11434
- Редовно обновявайте системата и модулите

---

*За повече информация вижте основния README.md файл или посетете [GitHub репозиторията](https://github.com/katehonz/gocode).*