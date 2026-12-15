# REST API v2

Префикс — /api. Все запросы и ответы используют JSON. Все id — UUID, время — RFC3339 со смещением (например, 2030-05-20T10:00:00+03:00). Для защищённого запроса используйте заголовок Authorization: Bearer <access_token>. Параметры времени в URL кодируйте через URLSearchParams или urlencode.

Успех — HTTP 200. Создание сущности возвращает {"id":"…"}, обычное изменение — {"ok":true}. Регистрация и вход возвращают id пользователя, role, access_token, refresh_token, must_change_password. Списки — JSON-массивы. Ошибки — {"error":"описание"}: 400 при ошибке формата или полей, 401 при ошибке аутентификации, 403 при ограничении роли, 404 при отсутствии доступного объекта и 409 при конфликте действий, состояния или интервалов.

## Пользователи

| Метод и путь | Доступ | Вход / результат |
|---|---|---|
| GET /health (без префикса) | Открытый | Проверка подключения к БД |
| POST /auth/register | Открытый | email, password, full_name, phone. Регистрация клиента и выдача токенов |
| POST /auth/login | Открытый | email, password |
| POST /auth/refresh | По refresh-токену | refresh_token |
| POST /auth/password | Все, в том числе при первом входе | old_password, new_password. Требуется повторный вход |
| GET /users/me | Все | Собственный профиль |
| PATCH /users/me | Все | Изменяемые поля full_name, phone |
| GET /users | Все | У администратора все, у менеджера клиенты, специалисты и свой профиль; у остальных свой профиль |
| POST /users | ADMIN | email, password, full_name, phone, role. Первая смена пароля обязательна |
| PATCH /users/:id | ADMIN | Любые из full_name, phone, role, is_active |
| GET /settings | Все | shop_name |
| PATCH /settings | ADMIN | shop_name |
| GET /audit | ADMIN | Последние 500 событий входа и администрирования |

Access-токен действует 15 минут, refresh-токен — 7 суток. Учётные данные проверяются при каждом защищённом вызове. Ответы с профилем исключают password_hash и внутреннюю версию токенов.

## Автомобили, услуги, запчасти

| Метод и путь | Доступ | Вход / результат |
|---|---|---|
| GET /cars | Все, выборка по роли | ?client_id=UUID — машины конкретного владельца. Для менеджера это позволяет впервые записать клиента, у которого ещё нет истории |
| POST /cars | CLIENT | brand, model, production_year, vin, plate |
| PUT /cars/:id | Владелец | Полный набор полей, как при создании |
| DELETE /cars/:id | Владелец | Удаляет новую машину, при наличии записей архивирует |
| GET /services | Все | Каталог. Архивные услуги доступны администратору |
| POST /services · PUT /services/:id | ADMIN | name, description, price, duration_minutes, необязательное is_active |
| GET /spare-parts | Сотрудники | Каталог деталей |
| POST /spare-parts · PUT /spare-parts/:id | MANAGER, ADMIN | name, article, price, необязательное is_active |

Цена в рублях, до двух знаков после точки. Для сведений о запчастях по своей машине клиент использует карточку наряда.

## Смены и запись

| Метод и путь | Доступ | Вход / результат |
|---|---|---|
| GET /specialist/schedule | SPECIALIST, MANAGER | Смены специалиста или всего сервиса |
| POST /specialist/schedule | SPECIALIST, MANAGER | starts_at, ends_at. Менеджер указывает specialist_id, специалист создаёт собственную смену |
| PATCH /specialist/schedule/:id | Владелец смены, MANAGER | starts_at, ends_at. Новый интервал должен вмещать имеющиеся активные записи |
| DELETE /specialist/schedule/:id | Владелец смены, MANAGER | Удаление свободной смены |
| GET /availability | CLIENT, MANAGER | service_id и starts_at. Свободные специалисты на конкретное время |
| GET /availability/slots | CLIENT, MANAGER | service_id и from. Доступные начала с шагом 15 минут на 24 часа от from |
| POST /appointments | CLIENT, MANAGER | car_id, service_id, starts_at, необязательные specialist_id и comment |
| GET /appointments · GET /appointments/:id | Все в пределах роли | Список и подробности |
| PATCH /appointments/:id | Владелец, MANAGER | action: confirm, reschedule, cancel, reject. Для переноса или подтверждения можно передать starts_at и specialist_id. Для отказа обязателен rejection_reason |
| GET /appointments/:id/history | Все в пределах роли | Смена статусов записи, наряда, работ и деталей с датой и автором |

NEW занимает интервал. При отсутствии specialist_id сервер выбирает свободного специалиста. Менеджер подтверждает запись; ответ содержит id наряда. При переносе клиентом требуется повторное подтверждение. Отмена и отказ освобождают время до начала ремонта. Загрузку специалиста дают смены и привязанные к нему записи.

## Ремонт

| Метод и путь | Доступ | Вход / результат |
|---|---|---|
| GET /work-orders · GET /work-orders/:id | Все в пределах роли | Карточки с works, parts, total, specialist_name. Опциональный ?car_id=UUID в списке для истории автомобиля |
| POST /work-orders | MANAGER | appointment_id. Получение одного наряда для подтверждённой записи; при подтверждении он создаётся автоматически |
| POST /work-orders/:id/works | MANAGER | description, price. Дополнительная работа для специалиста записи |
| GET /specialist/works | SPECIALIST | Назначенные работы |
| PATCH /specialist/works/:id | Назначенный SPECIALIST | status (IN_PROGRESS или DONE), note. Можно обновить одно примечание |
| PATCH /work-orders/:id | MANAGER, назначенный SPECIALIST | status. Специалист переводит активный наряд в WAITING_PARTS и обратно. Менеджер также переводит в READY, затем CLOSED |
| POST /spare-parts/orders | MANAGER, назначенный SPECIALIST | work_order_id, spare_part_id, quantity. Запчасть запрашивается во время ремонта |
| PATCH /spare-parts/orders/:id | MANAGER | status: ORDERED, RECEIVED или CANCELLED с учётом состояния |
| GET /notifications | CLIENT | История изменений статусов собственных нарядов, от новых к старым |

Нельзя выдать автомобиль с незавершённой работой или ожидаемой запчастью. При выдаче наряд становится CLOSED, запись — DONE. Для списка уведомлений интерфейс может периодически запрашивать /notifications.

## Общение

| Метод и путь | Доступ | Вход / результат |
|---|---|---|
| GET /contacts | CLIENT, SPECIALIST, MANAGER | Имя, роль и id адресатов |
| POST /consultations | CLIENT | specialist_id |
| GET /consultations | CLIENT, SPECIALIST, MANAGER | У участников свои консультации, у менеджера список для контроля |
| PATCH /consultations/:id/decision | Назначенный SPECIALIST | accept: true или false. При принятии требуется действующая смена и свободное время |
| PATCH /consultations/:id/finish | Участники | Завершение активного диалога, без тела |
| POST /messages | CLIENT, SPECIALIST, MANAGER | receiver_id, body. Опционально одна связь: appointment_id, work_order_id или consultation_id. Для диалога двух сотрудников укажите запись или наряд |
| GET /messages | Участники переписки | Входящие и исходящие сообщения |
| PATCH /messages/:id/read | Получатель | Отметка прочтения в read_at, без тела |

## Пример запроса

```bash
curl -s http://localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"client@example.test","password":"TestPassword123","full_name":"Клиент Тест","phone":"+79990000000"}'

curl -s http://localhost:8080/api/cars \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"brand":"Lada","model":"Vesta","production_year":2021,"vin":"XTA00000012345678","plate":"А123ВС52"}'
```

В ACCESS_TOKEN подставьте access_token из первого ответа.
