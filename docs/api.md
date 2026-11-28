# API

Живая документация со схемами: **https://polivalochka.ru/api/docs** (Swagger; «Authorize» — почта и пароль).

Всё под `/api`. Без токена открыты только `/health` и `/auth/token`. Ответ на чужую запись — 404.
PATCH меняет только переданные поля; явный `null` — тоже значение (`ended_at: null` снова зажигает лампу).

## Вход и аккаунт

| Метод | Путь | |
|---|---|---|
| POST | `/auth/token` | form: `username` (почта), `password` → `{access_token}` |
| GET | `/auth/me` | `{id, email, is_admin}` |
| POST | `/auth/password` | `{current_password, new_password}` → новый токен, остальные разлогиниваются |

## Админка (только `is_admin`, иначе 404)

| Метод | Путь | |
|---|---|---|
| GET | `/admin/users` | Список учёток |
| POST | `/admin/users` | `{email, password}` → 201; занятая почта 409, короткий пароль 400 |
| POST | `/admin/users/{id}/password` | `{password}` → 204, токены учётки отзываются |
| POST | `/admin/users/{id}/block` · `/unblock` | 204; себя — 400 |
| DELETE | `/admin/users/{id}` | 204, со всеми данными; себя — 400 |

## Растения

| Метод | Путь | |
|---|---|---|
| GET / POST | `/plants` | Список / создать |
| GET | `/plants/summary` | **Сводки всех растений одним запросом** (дашборд) |
| GET / PATCH / DELETE | `/plants/{id}` | |
| GET | `/plants/{id}/summary` | Сводка: `water` (последний полив и проверка грунта, статус по последнему касанию), `feed` (следующее удобрение и срок) + `fertilizers` (набор растения), `lamp` (часы сегодня), `repot` |
| GET | `/plants/{id}/history` | Лента событий; `?types=water&types=check`, `date_from`, `date_to` (YYYY-MM-DD) |
| GET | `/plants/{id}/stats/weekly` | `?weeks=8` (1–52): поливы, подкормки, часы лампы по неделям |

У растения (создание и PATCH) есть поля набора удобрений: `fertilizer_ids: int[]` (чужое или
несуществующее удобрение → 404) и `fertilizing_interval_days: int|null` (свой интервал подкормки,
`null` — как у удобрения; `<1` → 400). PATCH меняет только переданные поля, явный `null` интервала
значимый — снова «как у удобрения».
`foliar_interval_days: int|null` — листовая подкормка раз в N дней (`null` — не отслеживается, `<1` → 422).
В сводке растения листовая — отдельный блок `foliar {last_at, last_fertilizer_name, days_since,
interval_days, due_date, due_in_days, status}`; `feed` (корневая) и недельная статистика подкормок
считают только `method=root`. `foliar.next` — следующее удобрение для листовой по кругу своих записей
(среди удобрений набора с `foliar_dose_ml_per_l`; ни у одного нет дозы — весь набор).
`feeding_paused_until: "YYYY-MM-DD"|null` (PATCH; плохая дата → 422) — пауза подкормок: до этой даты
(не включая её) срок корневой и листовой не раньше конца паузы; в сводке идущая пауза — `feed.paused_until`.

## Журналы

Одинаковый CRUD: `GET /X?plant_id=&limit=`, `POST /X`, `GET|PATCH|DELETE /X/{id}`.

| X | Тело POST | |
|---|---|---|
| `waterings` | `{plant_id, watered_at?, note?}` | время по умолчанию — сейчас |
| `checks` | `POST /plants/{id}/checks` (пусто, 201 → `{id, plant_id, checked_at}`) · `DELETE /checks/{id}` | «проверил грунт» — сбрасывает счётчик растения |
| `feedings` | `{plant_id, fertilizer_type_id, method: root\|foliar, fed_at?, note?}` | `method=root` (по умолчанию) в той же транзакции создаёт полив (`watering_logs`), если в этот день полива ещё не было; удаление корневой подкормки убирает её автополив. `foliar` полив не создаёт. Удобрение не из набора растения — **422** |
| `repottings` | `{plant_id, repotted_at?, pot_size_before?, pot_size_after?, note?}` | обновляет `pot_size_l` растения |

## Свет

| Метод | Путь | |
|---|---|---|
| GET | `/light/geocode?q=Мытищи` | Поиск города (Open-Meteo) → `[{name, region, country, latitude, longitude}]` |
| GET | `/light/today` | Свет сегодня в городе учётки или `null` |

Город задаётся через `PATCH /settings` (`location_name`, `latitude`, `longitude`). В сводке растения
блок `light`: норма, солнечные часы, световой день, восход/закат, часы лампы по плану, итог, нехватка,
окно-подсказка и `lamp` (краткая сводка лампы растения).

## Лампы

| Метод | Путь | |
|---|---|---|
| GET | `/lamps` | Лампы учётки (без архивных): растения, режим, розетка, горит ли, расписание, досветка на сегодня |
| POST | `/lamps` | `{name, mode: auto/schedule/manual, device_id, device_name, morning_not_before, evening_not_after, plant_ids}`; `auto` без города — 400 |
| GET / PATCH / DELETE | `/lamps/{id}` | PATCH — поля как в POST, `plant_ids` — полная замена; DELETE — в архив (история сохраняется) |
| PUT | `/lamps/{id}/schedule` | `{intervals}` — только в режиме `schedule`; пересечения/конец раньше начала — 400 |
| POST | `/lamps/{id}/toggle` | Кнопка лампы; ответ как у `/lamp-sessions/toggle` + `plug_error` |
| POST | `/lamps/{id}/pause` | Пауза 10 мин: лампа гаснет, хвост продолжит сессию; лампа не горит — 409; повторная — продлевает паузу |
| DELETE | `/lamps/{id}/pause` | «Продолжить» раньше срока: хвост с `now`, конец сдвигается (auto); не на паузе — 409 |
| PUT | `/plants/{id}/lamp` | `{lamp_id или null}` — перенести растение |
| GET | `/yandex/devices` | Устройства Умного дома с вкл/выкл; без токена — 400. Успех снимает пометку «токен недействителен» |
| PUT | `/settings/yandex-token` | `{token или null}` — проверяется у Яндекса; токен в ответах не возвращается, в `GET /settings` — `yandex_status` |

> `yandex_status` принимает `none` (токен не задан), `ok` (рабочий), `invalid` (Яндекс отвечал 401/403).
> Пока `invalid`, команды розеткам в фоне не уходят на каждый тик: токен перепроверяется не чаще раза в
> 15 минут и снимает пометку после успеха — лампа оживает без повторного сохранения токена.

## Сессии лампы

| Метод | Путь | |
|---|---|---|
| POST | `/lamp-sessions/toggle` | `{plant_id}` — кнопка «Лампа» у растения (его лампы и соседей по ней); без лампы — 400 → `{is_on, session, previous_ended_at, plug_error}`: гасит горящую (в т.ч. по расписанию), иначе включает |
| GET | `/lamp-sessions` | `?lamp_id=`, `?open=true` |
| POST | `/lamp-sessions` | `{lamp_id, ...}` Ручная сессия; вторая горящая на ту же лампу → 409 |
| GET / PATCH / DELETE | `/lamp-sessions/{id}` | |

## Удобрения и настройки

| Метод | Путь | |
|---|---|---|
| GET / POST | `/fertilizers` | Имя уникально в пределах учётки (409) |
| GET / PATCH / DELETE | `/fertilizers/{id}` | Удаление не стирает историю подкормок |
| GET / PATCH | `/settings` | `{current_season: active\|dormant, notify_days_ahead: 0–14, location_name, latitude, longitude}` |

### Уведомления в Telegram

Все операции требуют авторизации и действуют в рамках текущей учётной записи.

- `GET /api/settings/telegram` возвращает имя бота, состояние подключения,
  настройку подкормок и действующую ссылку привязки, если она есть.
- `PUT /api/settings/telegram` принимает `{"token":"…"}`, проверяет токен
  и создаёт ссылку на личный чат. Токен хранится зашифрованным.
- `POST /api/settings/telegram/connect` подтверждает привязку после команды «Старт».
- `PATCH /api/settings/telegram` принимает `{"include_feeding":true}`.
- `POST /api/settings/telegram/test` отправляет проверочное сообщение.
- `DELETE /api/settings/telegram` отключает уведомления и удаляет токен.
