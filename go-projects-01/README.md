# Бэкенд-разработка на языке Go



# Окружение


- Операционная система: Windows 11

- Версия Go: go version go1.27.2 windows/amd64

- Редактор: VS Code


# Проверка сборки и оформления

  

go test ./...

  

go test -v ./internal/persistence

  

go fmt ./...

  

go build ./...

  

go vet ./...

  

Проверено: проект запускается локально.

  
  
# Практическая работа № 1. Знакомство с Go

## Выполнено


- Task 1: Выполнена первая программа

- Task 2: Заполнена карточка участника в card

- Task 3: Создан ковертер минут


  

## Запуск первой программы (ПР1)

  

Привет! Это моя первая первая программа на Go.

  

## Запуск go run ./cmd/card/main.go (ПР1)

```

Участник: Гугл

Группа: ТЭП-03-26

Курс: Бэкенд-разработка на языке Go

Завершено работ: 1

Интерес к бэкенду: true

```

## go run ./cmd/time-converter (ПР1: 12)

```

Введите количество минут: 12

Полных часов: 0

Оставшихся минут: 12

```



## Проверенные данные

  

- Task 1: Изменил приветствие: "Привет! Это моя первая первая программа на Go."

- Task 2: Создал карточку участника: инициализировал переменные разных типов (string, bool, int) и вывел их разными способами (Println, Printf)

- Task 3:

```

Введите количество минут: 12

Полных часов: 0

Оставшихся минут: 12

  

Введите количество минут: 0

Полных часов: 0

Оставшихся минут: 0

  

Введите количество минут: 59

Полных часов: 0

Оставшихся минут: 59

  

Введите количество минут: 60

Полных часов: 1

Оставшихся минут: 0

  

Введите количество минут: 125

Полных часов: 2

Оставшихся минут: 5

  

Введите количество минут: 1500

Полных часов: 25

Оставшихся минут: 0

  

Введите количество минут: -1

Ошибка: количество минут не должно быть отрицательным.

  

Введите количество минут: abc

Ошибка: нужно ввести целое число.

```


  

## Что осталось сделать


Все обязательные задания выполнены.


# Практическая работа № 2. Условия, циклы, функции и коллекции

## Выполнено

- Сводка статусов задач

- Функция перевода статуса

- Нумерованный список

- Функция подсчёта

- Словарь частот

## go run ./cmd/task-summary (ПР2)

```

Задач всего: 5

1. Новая

2. В работе

3. Завершена

4. Завершена

5. Новая

Завершено: 2

Статистика: new=2, in_progress=1, done=2

```

## Проверенные данные

- Обычный:

```

Задач всего: 5

1. Новая

2. В работе

3. Завершена

4. Завершена

5. Новая

Завершено: 2

```

- Пустой список

```

Задач всего: 0

Завершено: 0

Статистика: new=0, in_progress=0, done=0

```

- Одна задача

```

Задач всего: 1

1. Завершена

Завершено: 1

Статистика: new=0, in_progress=0, done=1

```

- Нет завершённых

```

Задач всего: 2

1. Новая

2. Новая

Завершено: 0

Статистика: new=2, in_progress=0, done=0

```

- Неизвестный статус statusLabel("blocked")

```

Задач всего: 5

1. Новая

2. В работе

3. Завершена

4. Завершена

5. Новая

Завершено: 2

Статистика: new=2, in_progress=1, done=2

Неизвестеный статус

```

- Неизвестный статус statusLabel("")

```

Задач всего: 5

1. Новая

2. В работе

3. Завершена

4. Завершена

5. Новая

Завершено: 2

Статистика: new=2, in_progress=1, done=2

Неизвестеный статус

```

## Что осталось сделать


Все обязательные задания выполнены.

# Практическая работа № 3. Структуры, методы и указатели

## Выполнено

В папке task-summary реализованы методы:

- Вывода

- Присвоение статуса done

- Установка приоритета

- Поиск элемента среза по ID

У элемента среза с ID = 2 установлен приоритет 3 и статус done. Посчитаны кол-во завершенных задач


## go run ./cmd/task-model (ПР3)

  

```

#1 Установить Go [done], приоритет 1

#2 Освоить функции [done], приоритет 3

#3 Изучить структуры [new], приоритет 3

Задач завершено: 2

Задача не найдена

```

##  Проверенные данные


- fmt.Print(tasks[0].SetPriority(0))

```

false

```

- fmt.Print(tasks[0].SetPriority(4))

```

false

```

- if findTaskByID(tasks, 99) == nil

```

Задача не найдена

```

- fmt.Print(findTaskByID([]Task{}, 0))

```

<nil>

```

- fmt.Printf("%+v\n",Task{})

```

{ID:0 Title: Status: Priority:0}

```

## Что осталось сделать


Все обязательные задания выполнены.

# Практическая работа № 4. Интерфейсы, ошибки и консольное приложение

## Выполнено

в папке task-cli реализованы методы:

- Add

- Get

- List

- Complete

- Delete

## go run ./cmd/task-cli (ПР4)

  

```

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: qwe123

Приоритет (1–3): 1

Создана задача #1

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

#1 qwe123 [new], приоритет 1

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 3

ID: 1

Готово

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

#1 qwe123 [done], приоритет 1

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 4

ID: 1

Готово

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

Список пуст

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 0

Работа приложения завершена

```


## Проверенные данные


```

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

Список пуст

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: Изучить Go

Приоритет (1–3): 2

Создана задача #1

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название:      

Приоритет (1–3): 1

Неверные данные

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: Тест

Приоритет (1–3): 0

Неверные данные

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: Тест

Приоритет (1–3): 4

Неверные данные

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: Написать API

Приоритет (1–3): 3

Создана задача #2

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 3

ID: 1

Готово

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

#1 Изучить Go [done], приоритет 2

#2 Написать API [new], приоритет 3

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 3

ID: 1

Готово

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

#1 Изучить Go [done], приоритет 2

#2 Написать API [new], приоритет 3

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 3

ID: 99

Такой задачи нет

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 4

ID: 1

Готово

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 2

#2 Написать API [new], приоритет 3

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 4

ID: 1

Такой задачи нет

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 1

Название: Новая задача

Приоритет (1–3): 1

Создана задача #3

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 67

Неизвестная команда

  

1 — добавить | 2 — список | 3 — завершить | 4 — удалить | 0 — выход

> 0

Работа приложения завершена

```

## Что осталось сделать

Все обязательные задания выполнены.

# Практическая работа № 5. Пакеты, Git, JSON и первые тесты

## Выполнено

В папке internal/persistance реализованы:

- Load

- Save

## go run ./cmd/task-cli-json (ПР5)

```

Файл данных: tasks.json

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: qwerty

Приоритет (1–3): 1

Добавлена задача ID: 1

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 2

#1 | qwerty | new | приоритет 1

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: qazwsx

Приоритет (1–3): 2

Добавлена задача ID: 2

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда:

Неизвестная команда

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: oiuyt

Приоритет (1–3): 2

Добавлена задача ID: 3

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 2

#1 | qwerty | new | приоритет 1

#2 | qazwsx | new | приоритет 2

#3 | oiuyt | new | приоритет 2

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 3

ID: 2

Изменение сохранено

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: pokjhbvc

Приоритет (1–3): 2

Добавлена задача ID: 4

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 4

ID: 4

Изменение сохранено

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 0

Приложение завершено

```

```

{

  "next_id": 5,

  "tasks": [

    {

      "id": 1,

      "title": "qwerty",

      "status": "new",

      "priority": 1

    },

    {

      "id": 2,

      "title": "qazwsx",

      "status": "done",

      "priority": 2

    },

    {

      "id": 3,

      "title": "oiuyt",

      "status": "new",

      "priority": 2

    }

  ]

}

```

## Проверенные данные



```

Файл данных: tasks.json

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: Изучить Go

Приоритет (1–3): 2

Добавлена задача ID: 1

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: Написать API

Приоритет (1–3): 3

Добавлена задача ID: 2

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 3

ID: 1

Изменение сохранено

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 2

#1 | Изучить Go | done | приоритет 2

#2 | Написать API | new | приоритет 3

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 0

Приложение завершено

PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-cli-json

Файл данных: tasks.json

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 2

#1 | Изучить Go | done | приоритет 2

#2 | Написать API | new | приоритет 3

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 4

ID: 1

Изменение сохранено

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 2

#2 | Написать API | new | приоритет 3

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 0

Приложение завершено

PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-cli-json

Файл данных: tasks.json

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название: Выспаться

Приоритет (1–3): 1

Добавлена задача ID: 3

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 1

Название:

Приоритет (1–3): 4

Некорректные данные задачи

  

1 — добавить; 2 — список; 3 — завершить; 4 — удалить; 0 — выход

Команда: 3

ID: -1

Задача не найдена

  

Ошибка приложения: декодирование json: invalid character 'o' looking for beginning of object key string

exit status 1

  

?       example.com/go-practice-01      [no test files]

?       example.com/go-practice-01/cmd/card     [no test files]

?       example.com/go-practice-01/cmd/experiments      [no test files]

?       example.com/go-practice-01/cmd/task-cli [no test files]

?       example.com/go-practice-01/cmd/task-cli-json    [no test files]

?       example.com/go-practice-01/cmd/task-model       [no test files]

?       example.com/go-practice-01/cmd/task-summary     [no test files]

?       example.com/go-practice-01/cmd/time-converter   [no test files]

ok      example.com/go-practice-01/internal/persistence (cached)

ok      example.com/go-practice-01/internal/tasks       (cached)

```

## Что осталось сделать


Все обязательные задания выполнены.

# Практическая работа № 6. PostgreSQL, SQL и связанные таблицы

## Выполнено

- Подключился к БД

- Заполнил БД

- Тестирование

- Выполнена самостоятельная часть

## sql (ПР6)

```

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/01_schema.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/02_seed.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/03_select.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/04_mutations.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/05_verify.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/06_assert_constraints.sql

docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/07_homework.sql

```

  
## Проверенные данные



```

INSERT INTO tasks (project_id, title, priority)

VALUES (999999, 'Несуществующий проект', 2);

  

ERROR:  insert or update on table "tasks" violates foreign key constraint "tasks_project_id_fkey"

DETAIL:  Key (project_id)=(999999) is not present in table "projects".

  
  

INSERT INTO tasks (project_id, title, priority)

SELECT id, 'Слишком высокий приоритет', 9

FROM projects WHERE name = 'Учебный бэкенд';

  

ERROR:  new row for relation "tasks" violates check constraint "tasks_priority_check"

DETAIL:  Failing row contains (11, 1, Слишком высокий приоритет, new, 9, 2026-11-24 11:18:49.358646+00).

  
  

INSERT INTO projects (name) VALUES ('   ');

  

ERROR:  new row for relation "projects" violates check constraint "projects_name_check"

DETAIL:  Failing row contains (4,    , 2026-11-24 11:19:13.30959+00).

  
  

DELETE FROM projects WHERE name = 'Учебный бэкенд';

  

ERROR:  update or delete on table "projects" violates foreign key constraint "tasks_project_id_fkey" on table "tasks"

DETAIL:  Key (id)=(1) is still referenced from table "tasks".

  
  

INSERT INTO projects (name) VALUES ('Учебный бэкенд');

  

ERROR:  duplicate key value violates unique constraint "projects_name_key"

DETAIL:  Key (name)=(Учебный бэкенд) already exists.

  

SELECT COUNT(*) FROM projects;

 count

-------

     2

(1 row)

  

SELECT COUNT(*) FROM tasks;

 count

-------

     4

(1 row)

  

```


## Что осталось сделать


Все обязательные задания выполнены.

# Практическая работа № 7. PostgreSQL из Go с помощью GORM

## Выполнено

1. Подключиться к существующей учебной базе tasks_lab со схемой ПР № 6; не изменять таблицы через миграции.
2. Разместить starter/cmd/task-db в cmd/task-db своего go-practice-01, установить GORM, проверить go env GOMOD.
3. Реализовать listProjects, listTasks, getTask с Preload и обработкой ошибок.
4. Реализовать createTask и completeTask, проверить результат в list.
5. Реализовать listProjectTasks по project_id и deleteTask с контролем числа затронутых строк.

## Подключение/запуск/проверка

```
$env:TASKS_DSN = 'host=127.0.0.1 port=55432 user=student password=YOUR_PASSWORD dbname=tasks_test sslmode=disable'

go run ./cmd/task-db projects

gofmt -w cmd/task-db
go test ./cmd/task-db
go vet ./cmd/task-db
```

## Проверенные данные

```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db projects
1 | Учебный бэкенд
2 | Мобильный клиент
3 | Аналитика
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db list
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=done | приоритет=2
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
4 | проект 2 (Мобильный клиент) | Настроить Flutter | статус=done | приоритет=2
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db create 999999 "Test" 2

2026/12/21 22:30:32 C:/MIREA/Элитное обучение/GoProjects/go-projects-01/cmd/task-db/repository.go:63 record not found
[5.168ms] [rows:0] SELECT * FROM "projects" WHERE id = 999999 ORDER BY "projects"."id" LIMIT 1
ошибка: ошибка поиска проекта 999999: record not found
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db list
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=done | приоритет=2
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
4 | проект 2 (Мобильный клиент) | Настроить Flutter | статус=done | приоритет=2
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db get 999999

2026/12/21 22:32:31 C:/MIREA/Элитное обучение/GoProjects/go-projects-01/cmd/task-db/repository.go:46 record not found
[6.170ms] [rows:0] SELECT * FROM "tasks" WHERE id = 999999 ORDER BY "tasks"."id" LIMIT 1
ошибка: задача 999999 не найдена: record not found
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db create 1 " " 2
ошибка: некорректные данные задачи 1: название должно быть непустым, приоритет от 1 до 3
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db create 1 "Test priority" 0
ошибка: некорректные данные задачи 1: название должно быть непустым, приоритет от 1 до 3
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db create 1 "Test priority" 4
ошибка: некорректные данные задачи 1: название должно быть непустым, приоритет от 1 до 3
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db create 1 "Delete test" 2
34 | проект 1 () | Delete test | статус=new | приоритет=2
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db delete 34
задача 34 удалена
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db delete 34
ошибка: задача 34 не найдена
exit status 1
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> go run ./cmd/task-db list
1 | проект 1 (Учебный бэкенд) | Временная задача | статус=done | приоритет=2
2 | проект 1 (Учебный бэкенд) | Написать API | статус=new | приоритет=3
3 | проект 1 (Учебный бэкенд) | Изучить Go | статус=new | приоритет=2
4 | проект 2 (Мобильный клиент) | Настроить Flutter | статус=done | приоритет=2
```
## Что осталось сделать


Все обязательные задания выполнены.

# Практическая работа № 8. HTTP-сервер на стандартной библиотеке Go

## Выполнено

1. Запустить сервер, вызвать GET /health и объяснить назначение http.ResponseWriter и *http.Request.
2. Реализовать GET /tasks с JSON, кодом 200 и ответом [] при пустом списке.
3. Реализовать POST /tasks: проверка Content-Type, ограничение 1 МиБ, один JSON-объект, отсутствие неизвестных полей, проверка title/priority, ответ 201.
4. После POST убедиться, что созданная задача появилась в GET /tasks.
5. Проверить ошибочные запросы: неверный заголовок — 415, недопустимые значения/JSON — 400, слишком большое тело — 413, неизвестный маршрут — 404, неподдерживаемый метод — 405.
6. Пройти go test ./internal/httpdemo, go test -race ./internal/httpdemo, go vet ./internal/httpdemo.

## Подключение/запуск/проверка

```
gofmt -w cmd/task-http/main.go internal/httpdemo
go run ./cmd/task-http
curl.exe -i http://localhost:8080/health
curl.exe -i http://localhost:8080/tasks
$body = '{"title":"Изучить HTTP","priority":2}'; Invoke-RestMethod -Uri "http://localhost:8080/tasks" -Method POST -ContentType "application/json" -Body $body  
```

## Проверенные данные

```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i http://localhost:8080/health
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Tue, 22 Dec 2026 09:58:15 GMT
Content-Length: 15

{"status":"ok"}
```

```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> $body = @{ title = "Study Go"; priority = 2 } | ConvertTo-Json
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> Invoke-RestMethod -Uri "http://localhost:8080/tasks" -Method POST -ContentType "application/json" -Body $body

id title    status priority
-- -----    ------ --------
 1 Study Go new           2


PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> Invoke-RestMethod -Uri "http://localhost:8080/tasks" -Method GET

id title    status priority
-- -----    ------ --------
 1 Study Go new           2

```
Неизвестное поле
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Test","priority":2,"unknown":"value"}'
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:13:49 GMT
Content-Length: 30

некорректный JSON
```
Пустое название
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"","priority":2}'
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:14:19 GMT
Content-Length: 30

некорректный JSON
```
Некорректныый JSON
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Test","priority":}'
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:14:41 GMT
Content-Length: 30

некорректный JSON
```
Неверный Content-Type
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: text/plain" -d 'Test'
HTTP/1.1 415 Unsupported Media Type
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:15:23 GMT
Content-Length: 50

требуется Content-Type: application/json
```
Слишком большое тело
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-binary "@..\body.json"
HTTP/1.1 100 Continue

HTTP/1.1 413 Request Entity Too Large
Connection: close
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:18:27 GMT
Content-Length: 39

слишком большое тело
```
2 JSON
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" --data-raw '{"title":"First","priority":2} {"title":"Second","priority":1}'
HTTP/1.1 400 Bad Request
Content-Type: text/plain; charset=utf-8
X-Content-Type-Options: nosniff
Date: Tue, 22 Dec 2026 10:21:01 GMT
Content-Length: 30

некорректный JSON
```
сброс
```
PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i http://localhost:8080/tasks
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Tue, 22 Dec 2026 10:22:16 GMT
Content-Length: 115

[{"id":1,"title":"Study Go","status":"new","priority":2},{"id":2,"title":"Test task","status":"new","priority":2}]

PS C:\MIREA\Элитное обучение\GoProjects\go-projects-01> curl.exe -i http://localhost:8080/tasks
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8
Date: Tue, 22 Dec 2026 10:22:57 GMT
Content-Length: 3

[]
```

## Инструкция
Запуск сервера:
```
go run ./cmd/task-http
```
В другом терминале проверка Get /health:
```
curl.exe -i http://localhost:8080/health
```
Ответ: {"status":"ok"}
Проверка POST /tasks:
```
$body = '{"title":"Study Go","priority":2}'; 
Invoke-RestMethod -Uri "http://localhost:8080/tasks" -Method POST -ContentType "application/json" -Body $body
```
Ответ:
```
id title    status priority
-- -----    ------ --------
 1 Study Go new           2
```
Проверка получения задачи:
```
Invoke-RestMethod -Uri "http://localhost:8080/tasks" -Method GET
```
Ответ:
```
id title    status priority
-- -----    ------ --------
 1 Study Go new           2
```