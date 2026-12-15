import React, { useEffect, useState } from "react";
import { DayBoard } from "./DayBoard";
import { api } from "./api";
import {
  Badge,
  Btn,
  Empty,
  Row,
  Section,
  choice,
  f,
  local,
  money,
  opts,
  states,
  when,
} from "./ui";
const carFields = [
  f("brand", "Марка"),
  f("model", "Модель"),
  f("production_year", "Год выпуска", "number", {
    min: 1886,
    max: new Date().getFullYear() + 1,
  }),
  f("plate", "Госномер"),
  f("vin", "VIN", "text", {
    pattern: "[A-HJ-NPR-Za-hj-npr-z0-9]{17}",
    minLength: 17,
    maxLength: 17,
  }),
];
export function Cars({ ctx: c }) {
  const edit = (x) =>
    c.form(
      x ? "Редактировать автомобиль" : "Добавить автомобиль",
      carFields,
      (v) => api(x ? "/cars/" + x.id : "/cars", x ? "PUT" : "POST", v),
      x,
    );
  return (
    <Section
      title="Гараж"
      action={
        c.role === "CLIENT" && (
          <Btn primary onClick={() => edit(null)}>
            Добавить автомобиль
          </Btn>
        )
      }
    >
      {c.d.cars.length ? (
        c.d.cars.map((x) => (
          <Row
            key={x.id}
            title={x.brand + " " + x.model}
            sub={[x.plate, x.production_year, x.vin, x.is_archived ? "Архив" : null]
              .filter(Boolean)
              .join(" · ")}
          >
            <Btn
              onClick={() =>
                c.setModal({
                  title: "История обслуживания",
                  view: <OrderHistory ctx={c} car={x.id} />,
                })
              }
            >
              История
            </Btn>
            {c.role === "CLIENT" && !x.is_archived && (
              <>
                <Btn onClick={() => edit(x)}>Изменить</Btn>
                <Btn
                  onClick={() =>
                    c.ask(
                      "Убрать автомобиль из гаража?",
                      "/cars/" + x.id,
                      "DELETE",
                    )
                  }
                >
                  Убрать
                </Btn>
              </>
            )}
          </Row>
        ))
      ) : (
        <Empty>Автомобилей пока нет</Empty>
      )}
    </Section>
  );
}
function OrderHistory({ ctx: c, car }) {
  const orders = c.d.orders.filter(
    (o) => o.car_id === car && o.status === "CLOSED",
  );
  return orders.length ? (
    orders.map((o) => (
      <Row
        key={o.id}
        title={o.works.map((w) => w.description).join(", ")}
        sub={when(o.updated_at) + " · " + money(o.total)}
        status={o.status}
      />
    ))
  ) : (
    <Empty>Завершённых ремонтов пока нет</Empty>
  );
}
export function Booking({ ctx: c, record, preset }) {
  const [car, setCar] = useState(record?.car_id || ""),
    [service, setService] = useState(record?.service_id || ""),
    [day, setDay] = useState(local(preset?.start || record?.starts_at || new Date()).slice(0, 10)),
    [slots, setSlots] = useState([]),
    [slot, setSlot] = useState(""),
    [comment, setComment] = useState(record?.comment || ""),
    [pending, setPending] = useState(false),
    [sending, setSending] = useState(false),
    [err, setErr] = useState(""),
    [revision, setRevision] = useState(0);
  useEffect(() => {
    let live = true;
    setSlots([]);
    setSlot("");
    setErr("");
    if (service && day) {
      setPending(true);
      const p = new URLSearchParams({
        service_id: service,
        from: new Date(day + "T00:00:00").toISOString(),
      });
      api("/availability/slots?" + p)
        .then((r) => {
          if (live) {
            const available = r.filter(s => local(s.starts_at).slice(0,10) === day);
            setSlots(available);
            const match = preset && available.findIndex(s => s.specialist_id === preset.specialist && +new Date(s.starts_at) === +new Date(preset.start));
            if (match >= 0 && preset) setSlot(String(match));
          }
        })
        .catch((e) => {
          if (live) setErr(e.message);
        })
        .finally(() => {
          if (live) setPending(false);
        });
    } else setPending(false);
    return () => {
      live = false;
    };
  }, [service, day, revision]);
  const manager = c.role === "MANAGER" && !record;
  const [owner, setOwner] = useState("");
  const [owned, setOwned] = useState([]);
  const [carError, setCarError] = useState("");
  useEffect(() => {
    let live = true;
    setOwned([]); setCarError("");
    if (manager && owner) api("/cars?" + new URLSearchParams({client_id: owner}))
      .then(rows => { if (live) setOwned(rows); })
      .catch(e => { if (live) setCarError(e.message); });
    return () => {live = false};
  }, [owner, manager]);
  const cars = (manager ? owned : c.d.cars).filter(x => !x.is_archived);
  if (!manager && !cars.length && !record)
    return (
      <Empty>
        {c.role === "CLIENT"
          ? "Сначала добавьте автомобиль в разделе «Автомобили»."
          : "Нет доступных автомобилей для оформления записи."}
      </Empty>
    );
  return (
    <form
      className="fields"
      onSubmit={async (e) => {
        e.preventDefault();
        if (slot === "") return;
        const x = slots[Number(slot)];
        setSending(true);
        setErr("");
        try {
          const v = {
            specialist_id: x.specialist_id,
            starts_at: x.starts_at,
            comment,
          };
          if (record)
            await api("/appointments/" + record.id, "PATCH", {
              ...v,
              action: "reschedule",
            });
          else
            await api("/appointments", "POST", {
              ...v,
              car_id: car,
              service_id: service,
            });
          await c.finish("Запись сохранена");
        } catch (e) {
          setErr(e.message);
        } finally {
          setSending(false);
        }
      }}
    >
      {manager && <label>Клиент<select aria-label="Клиент" required value={owner} onChange={e => {setOwner(e.target.value); setCar(""); setOwned([])}}>
        <option value="">Выберите клиента</option>{c.d.users.filter(u=>u.role==="CLIENT" && u.is_active).map(u=><option key={u.id} value={u.id}>{u.full_name} · {u.phone}</option>)}
      </select></label>}
      {carError && <p role="alert" className="err">{carError}</p>}
      <label>
        Автомобиль
        <select
          aria-label="Автомобиль"
          required
          value={car}
          disabled={!!record}
          onChange={(e) => setCar(e.target.value)}
        >
          <option value="">{manager && !owner ? "Сначала выберите клиента" : cars.length ? "Выберите автомобиль" : "У клиента нет доступных автомобилей"}</option>
          {cars.map((x) => (
            <option key={x.id} value={x.id}>
              {[x.brand, x.model, x.plate].join(" · ")}
            </option>
          ))}
        </select>
      </label>
      <label>
        Услуга
        <select
          aria-label="Услуга"
          required
          value={service}
          disabled={!!record}
          onChange={(e) => setService(e.target.value)}
        >
          <option value="">Выберите услугу</option>
          {c.d.services
            .filter((x) => x.is_active)
            .map((x) => (
              <option key={x.id} value={x.id}>
                {x.name} · {money(x.price)} · {x.duration_minutes} мин
              </option>
            ))}
        </select>
      </label>
      <label>
        Дата
        <input
          type="date"
          required
          min={local(new Date()).slice(0, 10)}
          value={day}
          onChange={(e) => setDay(e.target.value)}
        />
      </label>
      <label>
        Свободное время
        <select
          aria-label="Свободное время"
          value={slot}
          required
          onChange={(e) => setSlot(e.target.value)}
        >
          <option value="">
            {pending
              ? "Ищем свободное время…"
              : !service
                ? "Сначала выберите услугу"
                : slots.length
                  ? "Выберите время"
                  : "На эту дату нет свободных интервалов"}
          </option>
          {slots.map((x, i) => (
            <option value={i} key={x.starts_at + x.specialist_id}>
              {new Date(x.starts_at).toLocaleTimeString("ru-RU", {
                hour: "2-digit",
                minute: "2-digit",
              })}{" "}
              · {x.full_name}
            </option>
          ))}
        </select>
      </label>
      <label>
        Комментарий
        <textarea
          value={comment}
          onChange={(e) => setComment(e.target.value)}
        />
      </label>
      {err && (
        <p className="err">
          {err}{" "}
          <Btn onClick={() => setRevision((x) => x + 1)}>Обновить время</Btn>
        </p>
      )}
      <button className="primary" disabled={sending || slot === "" || pending}>
        Сохранить запись
      </button>
    </form>
  );
}
export function Timeline({ id }) {
  const [rows, set] = useState(),
    [error, fail] = useState("");
  useEffect(() => {
    api("/appointments/" + id + "/history")
      .then(set)
      .catch((e) => fail(e.message));
  }, [id]);
  const entities = {
    appointments: "Запись",
    work_orders: "Заказ-наряд",
    works: "Работа",
    spare_part_orders: "Запчасть",
  };
  return error ? (
    <p className="err">{error}</p>
  ) : rows ? (
    rows.map((r) => (
      <Row
        key={r.id}
        title={entities[r.entity]}
        sub={when(r.changed_at)}
        status={r.new_status}
      />
    ))
  ) : (
    <p>Загрузка…</p>
  );
}
export function Appointments({ ctx: c }) {
  const manage = c.role === "MANAGER",
    write = manage || c.role === "CLIENT";
  return (
    <Section
      title="Записи на обслуживание"
      action={
        write && (
          <Btn primary onClick={() => c.openBook()}>
            Новая запись
          </Btn>
        )
      }
    >
      {c.d.apps.length ? (
        c.d.apps.map((a) => {
          const path = "/appointments/" + a.id;
          const active = ["NEW", "CONFIRMED"].includes(a.status);
          return (
            <Row
              key={a.id}
              title={c.service(a.service_id)}
              sub={
                c.car(a.car_id) +
                " · " +
                when(a.starts_at) +
                (a.comment ? " · " + a.comment : "")
              }
              status={a.status}
            >
              <Btn
                onClick={() =>
                  c.setModal({
                    title: "Ход обслуживания",
                    view: <Timeline id={a.id} />,
                  })
                }
              >
                История
              </Btn>
              {write && active && (
                <>
                  <Btn onClick={() => c.openBook(a)}>Перенести</Btn>
                  <Btn
                    onClick={() =>
                      c.ask("Отменить запись?", path, "PATCH", {
                        action: "cancel",
                      })
                    }
                  >
                    Отменить
                  </Btn>
                </>
              )}
              {manage && a.status === "NEW" && (
                <>
                  <Btn
                    primary
                    onClick={() =>
                      c.ask(
                        "Подтвердить запись и открыть наряд?",
                        path,
                        "PATCH",
                        { action: "confirm" },
                      )
                    }
                  >
                    Подтвердить
                  </Btn>
                  <Btn
                    onClick={() =>
                      c.form(
                        "Отклонить запись",
                        [f("rejection_reason", "Причина")],
                        (v) => api(path, "PATCH", { ...v, action: "reject" }),
                      )
                    }
                  >
                    Отклонить
                  </Btn>
                </>
              )}
            </Row>
          );
        })
      ) : (
        <Empty>Записей пока нет</Empty>
      )}
    </Section>
  );
}
export function Schedule({ ctx: c }) {
  const manager = c.role === "MANAGER";
  const fields = [
    ...(manager
      ? [
          choice(
            "specialist_id",
            "Специалист",
            opts(
              c.d.users.filter((u) => u.role === "SPECIALIST" && u.is_active),
              (u) => u.full_name,
            ),
          ),
        ]
      : []),
    f("starts_at", "Начало смены", "datetime-local"),
    f("ends_at", "Конец смены", "datetime-local"),
  ];
  return (
    <>
      <DayBoard ctx={c} />
      <Section
        title="Рабочие смены"
        action={
          <Btn
            primary
            onClick={() =>
              c.form("Новая смена", fields, (v) =>
                api("/specialist/schedule", "POST", v),
              )
            }
          >
            Добавить смену
          </Btn>
        }
      >
        {c.d.shifts.length ? (
          c.d.shifts.map((s) => (
            <Row
              key={s.id}
              title={c.name(s.specialist_id)}
              sub={when(s.starts_at) + " — " + when(s.ends_at)}
            >
              <Btn onClick={() => c.form("Изменить смену", fields.filter(f=>f.key !== "specialist_id"), v=>api("/specialist/schedule/"+s.id,"PATCH",v), {starts_at:local(s.starts_at),ends_at:local(s.ends_at)})}>Изменить</Btn>
              <Btn
                onClick={() =>
                  c.ask(
                    "Удалить смену?",
                    "/specialist/schedule/" + s.id,
                    "DELETE",
                  )
                }
              >
                Удалить
              </Btn>
            </Row>
          ))
        ) : (
          <Empty>Смен пока нет</Empty>
        )}
      </Section>
      <Section title="Назначенные записи">
        {c.d.apps
          .filter((a) => ["NEW", "CONFIRMED", "IN_PROGRESS"].includes(a.status))
          .map((a) => (
            <Row
              key={a.id}
              title={c.service(a.service_id)}
              sub={when(a.starts_at) + " · " + c.car(a.car_id)}
              status={a.status}
            />
          ))}
      </Section>
    </>
  );
}
export function Orders({ ctx: c }) {
  const [expanded, set] = useState("");
  return (
    <Section title="Ремонты">
      {c.d.orders.length ? (
        c.d.orders.map((o) => (
          <div className="order" key={o.id}>
            <Row
              title={c.car(o.car_id)}
              sub={
                when(o.created_at) +
                " · " +
                o.specialist_name +
                " · " +
                money(o.total)
              }
              status={o.status}
            >
              <Btn onClick={() => set(expanded === o.id ? "" : o.id)}>
                {expanded === o.id ? "Свернуть" : "Открыть"}
              </Btn>
            </Row>
            {expanded === o.id && <OrderDetails ctx={c} o={o} />}
          </div>
        ))
      ) : (
        <Empty>После подтверждения записи здесь появится заказ-наряд</Empty>
      )}
    </Section>
  );
}
function OrderDetails({ ctx: c, o }) {
  const manager = c.role === "MANAGER",
    tech = c.role === "SPECIALIST",
    edit =
      (manager || tech) &&
      ["CREATED", "IN_PROGRESS", "WAITING_PARTS"].includes(o.status) &&
      ["CONFIRMED", "IN_PROGRESS"].includes(c.d.apps.find(a => a.id === o.appointment_id)?.status);
  const path = "/work-orders/" + o.id;
  const change = (text, status) => c.ask(text + "?", path, "PATCH", { status });
  return (
    <div className="details">
      <h3>Работы</h3>
      {o.works.map((w) => (
        <Row
          key={w.id}
          title={w.description}
          sub={[money(w.price), w.note].filter(Boolean).join(" · ")}
          status={w.status}
        >
          {edit &&
            tech &&
            o.status !== "WAITING_PARTS" &&
            w.status !== "DONE" && (
              <Btn
                primary
                onClick={() =>
                  c.form(
                    w.status === "NOT_STARTED"
                      ? "Начать работу"
                      : "Завершить работу",
                    [f("note", "Примечание", "textarea", { optional: true })],
                    (v) =>
                      api("/specialist/works/" + w.id, "PATCH", {
                        ...v,
                        status:
                          w.status === "NOT_STARTED" ? "IN_PROGRESS" : "DONE",
                      }),
                    { note: w.note },
                  )
                }
              >
                {w.status === "NOT_STARTED" ? "Начать" : "Завершить"}
              </Btn>
            )}
        </Row>
      ))}
      {edit && manager && (
        <Btn
          onClick={() =>
            c.form(
              "Добавить работу",
              [
                f("description", "Описание"),
                f("price", "Стоимость, ₽", "number", { min: 0, step: 0.01 }),
              ],
              (v) => api(path + "/works", "POST", v),
            )
          }
        >
          Добавить работу
        </Btn>
      )}
      <h3>Запчасти</h3>
      {!o.parts.length && <small>Запчастей в наряде пока нет</small>}
      {o.parts.map((p) => (
        <Row
          key={p.id}
          title={p.name}
          sub={
            p.article +
            " · " +
            p.quantity +
            " шт. · " +
            money(p.unit_price * p.quantity)
          }
          status={p.status}
        >
          {manager &&
            ["REQUESTED", "ORDERED"].includes(p.status) &&
            [
              "CANCELLED",
              p.status === "REQUESTED" ? "ORDERED" : "RECEIVED",
            ].map((s) => (
              <Btn
                key={s}
                onClick={() =>
                  c.ask(
                    "Изменить статус запчасти на «" + states[s] + "»?",
                    "/spare-parts/orders/" + p.id,
                    "PATCH",
                    { status: s },
                  )
                }
              >
                {states[s]}
              </Btn>
            ))}
        </Row>
      ))}
      <div className="actions">
        {edit && o.status !== "CREATED" && (
          <Btn
            onClick={() =>
              c.form(
                "Запросить запчасть",
                [
                  choice(
                    "spare_part_id",
                    "Запчасть",
                    opts(c.d.parts.filter(p => p.is_active), (x) => x.name + " · " + x.article),
                  ),
                  f("quantity", "Количество", "number", { min: 1, max: 10000 }),
                ],
                (v) =>
                  api("/spare-parts/orders", "POST", {
                    ...v,
                    work_order_id: o.id,
                  }),
                { quantity: 1 },
              )
            }
          >
            Запросить запчасть
          </Btn>
        )}
        {edit && o.status === "IN_PROGRESS" && (
          <Btn
            onClick={() =>
              change("Перейти к ожиданию запчастей", "WAITING_PARTS")
            }
          >
            Ожидать запчасти
          </Btn>
        )}
        {edit && o.status === "WAITING_PARTS" && (
          <Btn onClick={() => change("Возобновить ремонт", "IN_PROGRESS")}>
            Возобновить
          </Btn>
        )}
        {manager && o.status === "IN_PROGRESS" && (
          <Btn primary onClick={() => change("Подготовить к выдаче", "READY")}>
            Готов к выдаче
          </Btn>
        )}
        {manager && o.status === "READY" && (
          <Btn primary onClick={() => change("Подтвердить выдачу", "CLOSED")}>
            Выдать автомобиль
          </Btn>
        )}
      </div>
    </div>
  );
}
