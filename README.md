# Консольное приложение на Go

Простая программа для знакомства. Пользователь вводит имя и возраст, программа обрабатывает ввод и выводит приветствие.

## Возможности

 запрос имени и возраста
 защита от пустого ввода (пустое имя заменяется на "stranger")
 проверка возраста (отрицательный и слишком большой возраст)
 обработка ошибки если вместо числа ввели буквы

## Как запустить

Нужен установленный Go. В терминале перейдите в папку с файлом и напишите:
go run main.go

Чтобы скомпилировать в исполняемый файл:
go build main.go

## Пример работы
Hello, what is your name? Ivan
your name is: Ivan!
How old are you? 25
your age is: 25 !
nice to meet you, Ivan you are 25 years old

Пример с пустым именем:
Hello, what is your name?
your name is: stranger!
How old are you? 30
your age is: 30 !
nice to meet you, stranger you are 30 years old

Пример с ошибкой в возрасте:
Hello, what is your name? Ivan
your name is: Ivan!
How old are you? abc
sorry, i need a number

Пример с отрицательным возрастом:
Hello, what is your name? Ivan
your name is: Ivan!
How old are you? -5
negative age? really?

Пример с возрастом старше 150:
Hello, what is your name? Ivan
your name is: Ivan!
How old are you? 200
wow, you are immortal!
your age is: 200 !
nice to meet you, Ivan you are 200 years old

## Логика работы

1 Программа просит ввести имя
2 Если пользователь ничего не ввёл, имя становится "stranger"
3 Программа просит ввести возраст
4 Если введены буквы вместо цифр - программа завершается с сообщением об ошибке
5 Если возраст отрицательный - программа завершается
6 Если возраст больше 150 - выводится дополнительное сообщение
7 В конце программа выводит итоговое приветствие

## Системные требования

 Установленный Go
 Любая операционная система (Windows, Linux, macOS)

## Автор

Иван Третьяков 
