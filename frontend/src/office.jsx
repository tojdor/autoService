import React, { useState } from "react";
import { api } from "./api";
import {
  Btn,
  Fields,
  Empty,
  Row,
  Section,
  choice,
  f,
  money,
  opts,
  roles,
  when,
} from "./ui";
const active = choice("is_active", "Доступ", [
  ["yes", "Активен"],
  ["no", "Отключён"],
]);
const price = f("price", "Стоимость, ₽", "number", { min: 0, step: 0.01 });
export function Directory({ ctx: c }) {
  const admin = c.role === "ADMIN";
  const service = (x) =>
    c.form(
      x ? "Изменить услугу" : "Новая услуга",
      [
        f("name", "Название"),
        f("description", "Описание", "textarea", { optional: true }),
        price,
        f("duration_minutes", "Длительность, мин", "number", { min: 1, max: 1440 }),
        active,
      ],
      (v) =>
        api(x ? "/services/" + x.id : "/services", x ? "PUT" : "POST", {
          ...v,
          is_active: v.is_active === "yes",
        }),
      { ...x, is_active: x?.is_active === false ? "no" : "yes" },
    );
  const part = (x) =>
    c.form(
      x ? "Изменить запчасть" : "Новая запчасть",
      [f("name", "Название"), f("article", "Артикул"), price, active],
      (v) =>
        api(x ? "/spare-parts/" + x.id : "/spare-parts", x ? "PUT" : "POST", {...v,is_active:v.is_active === "yes"}),
      {...x,is_active:x?.is_active===false?"no":"yes"},
    );
  return (
    <>
      <Section
        title="Услуги"
        action={
          admin && (
            <Btn primary onClick={() => service()}>
              Добавить услугу
            </Btn>
          )
        }
      >
        {c.d.services.length ? (
          c.d.services.map((x) => (
            <Row
              key={x.id}
              title={x.name}
              sub={[
                money(x.price),
                x.duration_minutes + " мин",
                x.description,
                !x.is_active ? "Архив" : null,
              ]
                .filter(Boolean)
                .join(" · ")}
            >
              {admin && <Btn onClick={() => service(x)}>Изменить</Btn>}
            </Row>
          ))
        ) : (
          <Empty>Услуг пока нет</Empty>
        )}
      </Section>
      <Section
        title="Запчасти"
        action={<Btn onClick={() => part()}>Добавить запчасть</Btn>}
      >
        {c.d.parts.length ? (
          c.d.parts.map((x) => (
            <Row
              key={x.id}
              title={x.name}
              sub={x.article + " · " + money(x.price)}
            >
              <Btn onClick={() => part(x)}>Изменить</Btn>
            </Row>
          ))
        ) : (
          <Empty>Запчастей пока нет</Empty>
        )}
      </Section>
    </>
  );
}
export function People({ ctx: c }) {
  const roleField = choice("role", "Роль", Object.entries(roles));
  const edit = (x) =>
    c.form(
      x ? "Изменить пользователя" : "Создать пользователя",
      [
        f("full_name", "ФИО"),
        f("phone", "Телефон", "tel"),
        ...(!x
          ? [
              f("email", "Электронная почта", "email"),
              f("password", "Временный пароль", "password", { minLength: 8 }),
            ]
          : []),
        roleField,
        ...(x ? [active] : []),
      ],
      (v) =>
        x
          ? api("/users/" + x.id, "PATCH", { ...v, is_active: v.is_active === "yes" })
          : api("/users", "POST", v),
      x ? { ...x, is_active: x.is_active ? "yes" : "no" } : {},
    );
  return (
    <Section
      title="Учётные записи"
      action={
        <Btn primary onClick={() => edit()}>
          Создать пользователя
        </Btn>
      }
    >
      {c.d.users.map((x) => (
        <Row
          key={x.id}
          title={x.full_name}
          sub={[
            roles[x.role],
            x.email,
            x.is_active ? "Активен" : "Заблокирован",
          ].join(" · ")}
        >
          <Btn onClick={() => edit(x)}>Изменить</Btn>
        </Row>
      ))}
    </Section>
  );
}
export function Profile({ ctx: c }) {
  const x = c.d.me;
  return (
    <Section title="Контактные данные">
      <Row
        title={x.full_name}
        sub={[roles[c.role], x.email, x.phone].filter(Boolean).join(" · ")}
      >
        <Btn
          onClick={() =>
            c.form(
              "Редактировать профиль",
              [f("full_name", "ФИО"), f("phone", "Телефон", "tel")],
              (v) => api("/users/me", "PATCH", v),
              x,
            )
          }
        >
          Изменить
        </Btn>
        <Btn onClick={() => c.setModal({title:"Сменить пароль", view:<Fields fields={[
          f("old_password","Текущий пароль","password",{autoComplete:"current-password"}),
          f("new_password","Новый пароль","password",{minLength:8,autoComplete:"new-password"})
        ]} submit="Сменить пароль и выйти" onSubmit={async v => {await api("/auth/password","POST",v);c.logout()}}/>})}>Сменить пароль</Btn>
      </Row>
    </Section>
  );
}
export function Settings({ ctx: c }) {
  return (
    <>
      <Section title="Автосервис">
        <Row title={c.d.settings.shop_name}>
          <Btn
            onClick={() =>
              c.form(
                "Название автосервиса",
                [f("shop_name", "Название")],
                (v) => api("/settings", "PATCH", v),
                c.d.settings,
              )
            }
          >
            Изменить
          </Btn>
        </Row>
      </Section>
      <Section title="Журнал операций">
        {c.d.audit.map((x) => (
          <Row
            key={x.id}
            title={x.action}
            sub={when(x.created_at) + " · " + c.name(x.actor_id)}
          />
        ))}
      </Section>
    </>
  );
}
export function Chat({ ctx: c }) {
  const [filter, setFilter] = useState("");
  const mine = c.d.me.id,
    contacts = c.d.contacts;
  const startMessage = (conv) => {
    let receiver =
      conv && (conv.client_id === mine ? conv.specialist_id : conv.client_id);
    const fields = [
      ...(!conv
        ? [
            choice(
              "receiver_id",
              "Получатель",
              opts(contacts, (x) => x.full_name + " · " + roles[x.role]),
            ),
            choice(
              "context",
              "Запись или наряд",
              [
                ...c.d.apps.map(x=>["appointment_id:"+x.id,"Запись · "+c.service(x.service_id)+" · "+when(x.starts_at)]),
                ...c.d.orders.map(x=>["work_order_id:"+x.id,"Наряд · "+c.car(x.car_id)+" · "+when(x.created_at)])
              ],
              { optional: true },
            ),
          ]
        : []),
      f("body", "Сообщение", "textarea", { maxLength: 4000 }),
    ];
    c.form(
      "Написать сообщение",
      fields,
      ({context, ...v}) => {
        if (context) {
          const [field, id] = context.split(":");
          v[field] = id;
        }
        return api("/messages","POST",conv ? {...v, receiver_id:receiver, consultation_id:conv.id} : v);
      },
      {},
      "Отправить",
    );
  };
  const conversation = c.d.consults.find((x) => x.id === filter);
  const messages = c.d.messages.filter(
    (x) => !filter || x.consultation_id === filter,
  );
  return (
    <>
      <Section
        title="Консультации"
        action={
          c.role === "CLIENT" && (
            <Btn
              onClick={() =>
                c.form(
                  "Запросить консультацию",
                  [
                    choice(
                      "specialist_id",
                      "Специалист",
                      opts(
                        contacts.filter((x) => x.role === "SPECIALIST"),
                        (x) => x.full_name,
                      ),
                    ),
                  ],
                  (v) => api("/consultations", "POST", v),
                )
              }
            >
              Запросить консультацию
            </Btn>
          )
        }
      >
        {c.d.consults.length ? (
          c.d.consults.map((x) => (
            <Row
              key={x.id}
              title={c.name(x.specialist_id) + " · " + c.name(x.client_id)}
              sub={when(x.started_at || x.requested_at)}
              status={x.status}
            >
              {c.role !== "MANAGER" && (
                <Btn onClick={() => setFilter(x.id)}>Переписка</Btn>
              )}
              {x.status === "REQUESTED" &&
                c.role === "SPECIALIST" &&
                [true, false].map((a) => (
                  <Btn
                    key={String(a)}
                    onClick={() =>
                      c.ask(
                        a ? "Принять консультацию?" : "Отклонить запрос?",
                        "/consultations/" + x.id + "/decision",
                        "PATCH",
                        { accept: a },
                      )
                    }
                  >
                    {a ? "Принять" : "Отклонить"}
                  </Btn>
                ))}
              {x.status === "OPEN" && c.role !== "MANAGER" && (
                <Btn
                  onClick={() =>
                    c.ask(
                      "Завершить консультацию?",
                      "/consultations/" + x.id + "/finish",
                      "PATCH",
                    )
                  }
                >
                  Завершить
                </Btn>
              )}
            </Row>
          ))
        ) : (
          <Empty>Консультаций пока нет</Empty>
        )}
      </Section>
      <Section
        title={filter ? "Переписка консультации" : "Мои сообщения"}
        action={
          <div className="actions">
            {filter && <Btn onClick={() => setFilter("")}>Все сообщения</Btn>}
            {(!filter || conversation?.status === "OPEN") && (
              <Btn primary onClick={() => startMessage(conversation)}>
                Написать
              </Btn>
            )}
          </div>
        }
      >
        {messages.length ? (
          messages
            .slice()
            .reverse()
            .map((x) => (
              <Row
                key={x.id}
                title={
                  x.sender_id === mine
                    ? "Вы → " + c.name(x.receiver_id)
                    : c.name(x.sender_id) + " → Вам"
                }
                sub={when(x.sent_at) + " · " + x.body}
              >
                {!x.read_at && x.receiver_id === mine && (
                  <Btn
                    onClick={() =>
                      c.ask(
                        "Отметить сообщение прочитанным?",
                        "/messages/" + x.id + "/read",
                        "PATCH",
                      )
                    }
                  >
                    Прочитано
                  </Btn>
                )}
              </Row>
            ))
        ) : (
          <Empty>Сообщений пока нет</Empty>
        )}
      </Section>
    </>
  );
}
