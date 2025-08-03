# Contributing to GoCode / Принос към GoCode

[English](#english) | [Български](#bulgarian)

---

<a name="english"></a>
## 🇬🇧 English

Thank you for your interest in contributing to GoCode! This document provides guidelines and instructions for contributing.

### Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for everyone.

### How to Contribute

#### Reporting Bugs

1. Check if the issue already exists in GitHub Issues
2. Create a new issue with:
   - Clear title and description
   - Steps to reproduce
   - Expected vs actual behavior
   - System information (OS, Go version, Ollama version)

#### Suggesting Features

1. Check existing issues and discussions
2. Open a new issue with `[Feature Request]` prefix
3. Describe the feature and its use cases
4. Explain why it would benefit the project

#### Submitting Code

1. **Fork the repository**
   ```bash
   git clone https://github.com/yourusername/gocode.git
   cd gocode
   ```

2. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Follow Go best practices
   - Add tests for new functionality
   - Update documentation if needed

4. **Test your changes**
   ```bash
   make test
   make fmt
   make lint
   ```

5. **Commit with meaningful messages**
   ```bash
   git commit -m "feat: add new tool for file operations"
   ```

6. **Push and create Pull Request**
   ```bash
   git push origin feature/your-feature-name
   ```

### Development Guidelines

#### Code Style

- Follow standard Go formatting (`gofmt`)
- Use meaningful variable and function names
- Add comments for exported functions
- Keep functions focused and small

#### Testing

- Write unit tests for new features
- Ensure all tests pass before submitting PR
- Aim for good test coverage

#### Documentation

- Update README.md for user-facing changes
- Add godoc comments for exported types and functions
- Include examples where helpful

### Pull Request Process

1. Ensure all tests pass
2. Update documentation
3. Add description of changes in PR
4. Link related issues
5. Wait for review and address feedback

---

<a name="bulgarian"></a>
## 🇧🇬 Български

Благодарим ви за интереса към принос в GoCode! Този документ предоставя насоки и инструкции за принос.

### Кодекс за поведение

Участвайки в този проект, вие се съгласявате да поддържате уважителна и приобщаваща среда за всички.

### Как да допринесете

#### Докладване на бъгове

1. Проверете дали проблемът вече съществува в GitHub Issues
2. Създайте нов issue с:
   - Ясно заглавие и описание
   - Стъпки за възпроизвеждане
   - Очаквано срещу действително поведение
   - Системна информация (ОС, Go версия, Ollama версия)

#### Предлагане на функции

1. Проверете съществуващите issues и дискусии
2. Отворете нов issue с префикс `[Feature Request]`
3. Опишете функцията и нейните случаи на употреба
4. Обяснете защо би била полезна за проекта

#### Изпращане на код

1. **Форкнете хранилището**
   ```bash
   git clone https://github.com/yourusername/gocode.git
   cd gocode
   ```

2. **Създайте feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Направете вашите промени**
   - Следвайте най-добрите практики на Go
   - Добавете тестове за нова функционалност
   - Актуализирайте документацията при нужда

4. **Тествайте вашите промени**
   ```bash
   make test
   make fmt
   make lint
   ```

5. **Комитнете със смислени съобщения**
   ```bash
   git commit -m "feat: добавяне на нов инструмент за файлови операции"
   ```

6. **Пушнете и създайте Pull Request**
   ```bash
   git push origin feature/your-feature-name
   ```

### Насоки за разработка

#### Стил на кода

- Следвайте стандартното Go форматиране (`gofmt`)
- Използвайте смислени имена на променливи и функции
- Добавяйте коментари за експортирани функции
- Дръжте функциите фокусирани и малки

#### Тестване

- Пишете unit тестове за нови функции
- Уверете се, че всички тестове минават преди изпращане на PR
- Стремете се към добро тестово покритие

#### Документация

- Актуализирайте README.md за промени видими за потребителите
- Добавяйте godoc коментари за експортирани типове и функции
- Включвайте примери където е полезно

### Процес на Pull Request

1. Уверете се, че всички тестове минават
2. Актуализирайте документацията
3. Добавете описание на промените в PR
4. Свържете свързани issues
5. Изчакайте преглед и адресирайте обратната връзка