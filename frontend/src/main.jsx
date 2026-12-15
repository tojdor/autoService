import React, { useCallback, useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  BrowserRouter,
  Link,
  useLocation,
  useNavigate,
} from "react-router-dom";
import {
  LayoutDashboard,
  CarFront,
  CalendarDays,
  ClipboardList,
  Users,
  Layers,
  MessageSquare,
  UserRound,
  Clock3,
  LogOut,
  Menu,
  ArrowUpRight,
  RefreshCw,
  Settings2,
  X,
} from "lucide-react";
import "@fontsource-variable/manrope/index.css";
import { api, save, session } from "./api";
import {
  Brand,
  Fields,
  Modal,
  Btn,
  Section,
  Row,
  Empty,
  roles,
  f,
  when,
} from "./ui";
import { Cars, Booking, Appointments, Schedule, Orders } from "./work";
import { Directory, People, Chat, Profile, Settings } from "./office";
import "./style.css";
const pages = {
  home: ["Обзор", LayoutDashboard],
  cars: ["Автомобили", CarFront],
  appointments: ["Записи", CalendarDays],
  orders: ["Заказ-наряды", ClipboardList],
  schedule: ["Расписание", Clock3],
  directory: ["Справочники", Layers],
  people: ["Пользователи", Users],
  chat: ["Сообщения", MessageSquare],
  profile: ["Мой профиль", UserRound],
  settings: ["Настройки", Settings2],
};
const menus = {
  CLIENT: ["home", "cars", "appointments", "orders", "chat", "profile"],
  MANAGER: [
    "home",
    "appointments",
    "schedule",
    "orders",
    "cars",
    "directory",
    "chat",
    "profile",
  ],
  SPECIALIST: [
    "home",
    "schedule",
    "appointments",
    "orders",
    "cars",
    "chat",
    "profile",
  ],
  ADMIN: [
    "home",
    "people",
    "directory",
    "appointments",
    "orders",
    "cars",
    "settings",
    "profile",
  ],
};
function Login({ staff, onLogin, forced }) {
  const [reg, setReg] = useState(false);
  const [done, setDone] = useState(false);
  const fields = forced
    ? [
        f("old_password", "Временный пароль", "password"),
        f("new_password", "Новый пароль", "password", { minLength: 8 }),
      ]
    : [
        ...(reg ? [f("full_name", "ФИО"), f("phone", "Телефон", "tel")] : []),
        f("email", "Электронная почта", "email", { autoComplete: "email" }),
        f("password", "Пароль", "password", {
          minLength: reg ? 8 : 1,
          autoComplete: reg ? "new-password" : "current-password",
        }),
        ...(reg ? [f("confirm", "Подтвердите пароль", "password")] : []),
      ];
  return (
    <div className="login">
      <aside className="poster">
        <Brand />
        <div className="posterText">
          <span className="eyebrow">АВТОСЕРВИС</span>
          <h1>{staff ? "Рабочий кабинет" : "Мой автосервис"}</h1>
          <p>
            {staff
              ? "Расписание, заказ-наряды и работа команды."
              : "Запись на обслуживание и история ремонта вашего автомобиля."}
          </p>
        </div>
        <div className="road" aria-hidden="true">
          <b />
          <i />
        </div>
      </aside>
      <main className="loginBody">
        <div className="loginBox">
          {!forced && (
            <div className="switch">
              <Link className={!staff ? "selected" : ""} to="/">
                Клиентам
              </Link>
              <Link className={staff ? "selected" : ""} to="/staff">
                Сотрудникам
              </Link>
            </div>
          )}
          <h2>
            {forced
              ? "Смена пароля"
              : reg
                ? "Создать аккаунт"
                : "Войти в кабинет"}
          </h2>
          <p>
            {forced
              ? "Для первого входа задайте личный пароль."
              : done
                ? "Пароль изменён. Войдите с новым паролем."
                : staff
                  ? "Используйте учётную запись сотрудника."
                  : reg
                    ? "Введите данные для записи в автосервис."
                    : "Введите почту и пароль от вашего аккаунта."}
          </p>
          <Fields
            key={[staff, reg, !!forced, done].join("-")}
            fields={fields}
            submit={
              forced ? "Сменить пароль" : reg ? "Зарегистрироваться" : "Войти"
            }
            onSubmit={async (v) => {
              if (forced) {
                await api("/auth/password", "POST", v);
                save(null);
                setDone(true);
                onLogin(null);
                return;
              }
              if (reg && v.password !== v.confirm)
                throw Error("Пароли не совпадают");
              delete v.confirm;
              const s = await api(
                reg ? "/auth/register" : "/auth/login",
                "POST",
                v,
              );
              if (staff === (s.role === "CLIENT"))
                throw Error(
                  staff
                    ? "Выберите вкладку «Клиентам»."
                    : "Выберите вкладку «Сотрудникам».",
                );
              save(s);
              onLogin(s);
            }}
          />
          {!staff && !forced && (
            <button className="textBtn" onClick={() => setReg(!reg)}>
              {reg ? "Уже есть аккаунт? Войти" : "Создать аккаунт клиента"}
            </button>
          )}
          {forced && (
            <button
              className="textBtn"
              onClick={() => {
                save(null);
                onLogin(null);
              }}
            >
              Выйти
            </button>
          )}
        </div>
      </main>
    </div>
  );
}
const common = {
  me: "/users/me",
  cars: "/cars",
  services: "/services",
  apps: "/appointments",
  orders: "/work-orders",
  settings: "/settings",
};
function endpoints(role) {
  const paths = { ...common };
  if (role !== "ADMIN")
    Object.assign(paths, {
      messages: "/messages",
      contacts: "/contacts",
      consults: "/consultations",
    });
  if (role === "CLIENT") paths.notes = "/notifications";
  else paths.parts = "/spare-parts";
  if (["ADMIN", "MANAGER"].includes(role)) paths.users = "/users";
  if (["SPECIALIST", "MANAGER"].includes(role))
    paths.shifts = "/specialist/schedule";
  if (role === "ADMIN") paths.audit = "/audit";
  return paths;
}
function Dashboard({ ctx, go }) {
  const { d, role, openBook } = ctx;
  const current = d.apps.filter((x) =>
    ["NEW", "CONFIRMED", "IN_PROGRESS"].includes(x.status),
  );
  const orders = d.orders.filter(
    (x) => !["CLOSED", "CANCELLED"].includes(x.status),
  );
  const notices = d.notes || [];
  return (
    <>
      <div className="banner">
        <div>
          <span className="eyebrow">{roles[role]}</span>
          <h2>{d.settings.shop_name}</h2>
          <p>
            {role === "CLIENT"
              ? "Ваши автомобили и обслуживание"
              : role === "ADMIN"
                ? "Управление автосервисом"
                : "Работа автосервиса сегодня"}
          </p>
        </div>
        {role === "CLIENT" ? (
          <Btn primary onClick={() => openBook()}>
            Записаться <ArrowUpRight size={17} />
          </Btn>
        ) : (
          <CarFront size={52} />
        )}
      </div>
      <div className="metrics">
        {[
          ["Активные записи", current.length, "appointments", CalendarDays],
          ["Открытые наряды", orders.length, "orders", ClipboardList],
          role === "ADMIN"
            ? ["Пользователи", d.users.length, "people", Users]
            : [
                "Автомобили",
                d.cars.filter((x) => !x.is_archived).length,
                "cars",
                CarFront,
              ],
        ].map(([t, n, p, I]) => (
          <button key={p} onClick={() => go(p)}>
            <I size={20} />
            <b>{n}</b>
            <span>{t}</span>
          </button>
        ))}
      </div>
      <Section title="Активные записи">
        {current.length ? (
          current
            .slice()
            .sort((a, b) => a.starts_at.localeCompare(b.starts_at))
            .slice(0, 4)
            .map((a) => (
              <Row
                key={a.id}
                title={ctx.service(a.service_id)}
                sub={ctx.car(a.car_id) + " · " + when(a.starts_at)}
                status={a.status}
              />
            ))
        ) : (
          <Empty>Активных записей пока нет</Empty>
        )}
      </Section>
      {role === "CLIENT" && (
        <Section title="Уведомления">
          {notices.length ? (
            notices
              .slice(0, 8)
              .map((x) => (
                <Row
                  key={x.id}
                  title="Статус ремонта изменился"
                  sub={when(x.changed_at)}
                  status={x.new_status}
                />
              ))
          ) : (
            <Empty>Здесь появятся изменения по вашему ремонту</Empty>
          )}
        </Section>
      )}
    </>
  );
}
function Workspace({ s, logout }) {
  const role = s.role,
    base = role === "CLIENT" ? "" : "/staff";
  const nav = useNavigate(),
    loc = useLocation();
  const page =
    loc.pathname
      .split("/")
      .filter((x) => x && x !== "staff")
      .at(-1) || (role === "MANAGER" ? "schedule" : "home");
  const go = (p) => nav(base + "/" + p);
  const [d, setData] = useState(null),
    [error, setError] = useState(""),
    [modal, setModal] = useState(null),
    [notice, setNotice] = useState(""),
    [mobile, setMobile] = useState(false);
  const seq = useRef(0);
  const load = useCallback(async () => {
    const n = ++seq.current;
    try {
      const pairs = await Promise.all(
        Object.entries(endpoints(role)).map(async ([key, url]) => [
          key,
          await api(url),
        ]),
      );
      if (n === seq.current) {
        setData(Object.fromEntries(pairs));
        setError("");
      }
    } catch (e) {
      if (n === seq.current) setError(e.message);
    }
  }, [role]);
  useEffect(() => {
    load();
    const t = setInterval(() => {
      if (!document.hidden) load();
    }, 30000);
    return () => {
      ++seq.current;
      clearInterval(t);
    };
  }, [load]);
  useEffect(() => {
    setMobile(false);
    setModal(null);
    setNotice("");
  }, [loc.pathname]);
  useEffect(() => {
    if (
      !menus[role].includes(page) ||
      (role === "CLIENT") === loc.pathname.startsWith("/staff")
    )
      nav(base + "/", { replace: true });
  }, [page, role, loc.pathname]);
  const finish = async (text = "Сохранено") => {
    setModal(null);
    setNotice(text);
    await load();
  };
  const form = (title, fields, submit, initial = {}, label = "Сохранить") =>
    setModal({
      title,
      view: (
        <Fields
          fields={fields}
          initial={initial}
          submit={label}
          onSubmit={async (v) => {
            await submit(v);
            await finish();
          }}
        />
      ),
    });
  const ask = (title, path, method, data) =>
    form(title, [], () => api(path, method, data), {}, "Подтвердить");
  const ctx = d && {
    d,
    role,
    form,
    logout,
    ask,
    finish,
    setModal,
    load,
    go,
    car: (id) => {
      const c = d.cars.find((x) => x.id === id);
      return c ? [c.brand, c.model, c.plate].join(" · ") : "Автомобиль";
    },
    service: (id) => d.services.find((x) => x.id === id)?.name || "Услуга",
    name: (id) =>
      [d.me, ...(d.users || []), ...(d.contacts || [])].find((x) => x.id === id)
        ?.full_name || "Участник",
  };
  if (ctx)
    ctx.openBook = (a, preset) =>
      setModal({
        title: a ? "Перенос записи" : "Запись на обслуживание",
        view: <Booking ctx={ctx} record={a} preset={preset} />,
      });
  const screens = {
    cars: Cars,
    appointments: Appointments,
    orders: Orders,
    schedule: Schedule,
    directory: Directory,
    people: People,
    chat: Chat,
    profile: Profile,
    settings: Settings,
  };
  const Screen = screens[page];
  return (
    <div className="app">
      <aside className={"side " + (mobile ? "show" : "")}>
        <Brand />
        <button
          className="closeNav icon"
          onClick={() => setMobile(false)}
          aria-label="Закрыть меню"
        >
          <X />
        </button>
        
        <nav>
          {menus[role].map((p) => {
            const [label, Icon] = pages[p];
            return (
              <Link
                key={p}
                to={base + "/" + p}
                aria-current={page === p ? "page" : undefined} className={page === p ? "active" : ""}
              >
                <Icon size={18} />
                {label}
              </Link>
            );
          })}
        </nav>
        <div className="sideFoot">
          <small>{roles[role]}</small>
          <b>{d?.me.full_name}</b>
          <button onClick={logout}>
            <LogOut size={16} /> Выйти
          </button>
        </div>
      </aside>
      <main className="workspace">
        <header>
          <button
            className="hamb icon"
            onClick={() => setMobile(true)}
            aria-label="Открыть меню"
          >
            <Menu />
          </button>
          <span>Автосервис / {roles[role]}</span>
          <button className="icon" onClick={load} aria-label="Обновить данные">
            <RefreshCw size={17} />
          </button>
        </header>
        <div className="page">
          <h1>{pages[page]?.[0] || "Обзор"}</h1>
          {error && (
            <p className="err" role="alert">
              {error} <Btn onClick={load}>Повторить</Btn>
            </p>
          )}
          {notice && (
            <p role="status" className="notice">
              {notice}
            </p>
          )}
          {d ? (
            Screen ? (
              <Screen ctx={ctx} />
            ) : (
              <Dashboard ctx={ctx} go={go} />
            )
          ) : (
            !error && <p>Загрузка…</p>
          )}
        </div>
      </main>
      {modal && (
        <Modal title={modal.title} onClose={() => setModal(null)}>
          {modal.view}
        </Modal>
      )}
    </div>
  );
}
function App() {
  const loc = useLocation(),
    [s, set] = useState(session);
  useEffect(() => {
    const clear = () => set(null);
    window.addEventListener("signedout", clear);
    return () => window.removeEventListener("signedout", clear);
  }, []);
  const staff = loc.pathname.startsWith("/staff");
  if (!s || s.must_change_password)
    return (
      <Login
        key={staff ? "staff" : "client"}
        staff={staff}
        forced={s?.must_change_password}
        onLogin={set}
      />
    );
  return (
    <Workspace
      key={s.id}
      s={s}
      logout={() => {
        save(null);
        set(null);
      }}
    />
  );
}
createRoot(document.getElementById("root")).render(
  <BrowserRouter>
    <App />
  </BrowserRouter>,
);
