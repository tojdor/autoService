import React, { useState } from "react";
import { Dialog, DialogTitle, DialogContent } from "@mui/material";
import { useForm } from "react-hook-form";
import * as yup from "yup";
import { Wrench, X, Inbox } from "lucide-react";
export const roles = {
  ADMIN: "Администратор",
  CLIENT: "Клиент",
  SPECIALIST: "Специалист",
  MANAGER: "Менеджер",
};
export const states = {
  NEW: "Новая",
  CONFIRMED: "Подтверждена",
  CANCELLED: "Отменено",
  REJECTED: "Отклонено",
  IN_PROGRESS: "В работе",
  DONE: "Завершено",
  CREATED: "Открыт",
  WAITING_PARTS: "Ожидает запчасти",
  READY: "Готов к выдаче",
  CLOSED: "Выдан",
  NOT_STARTED: "Назначена",
  ORDERED: "Заказано",
  RECEIVED: "Получено",
  REQUESTED: "Запрошено",
  OPEN: "Активна",
  FINISHED: "Завершена",
};
export const money = (n) =>
  new Intl.NumberFormat("ru-RU", {
    style: "currency",
    currency: "RUB",
    maximumFractionDigits: 2,
  }).format(Number(n));
export const when = (t) =>
  new Date(t).toLocaleString("ru-RU", {
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    year: "numeric",
  });
export const local = (t) => {
  const d = new Date(t);
  return new Date(+d - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
};
export const f = (key, label, type = "text", extra = {}) => ({
  key,
  label,
  type,
  ...extra,
});
export const choice = (key, label, options, extra = {}) =>
  f(key, label, "select", { options, ...extra });
export const opts = (items, label) => items.map((i) => [i.id, label(i)]);
export function Brand() {
  return (
    <span className="brand">
      <i>
        <Wrench size={20} />
      </i>
      Починим всё<span className="brandDot">.</span>
    </span>
  );
}
export function Badge({ s }) {
  return <span className={"badge " + s}>{states[s] || s}</span>;
}
export function Empty({ children }) {
  return (
    <div className="empty">
      <Inbox size={24} />
      <span>{children}</span>
    </div>
  );
}
export function Row({ title, sub, children, status }) {
  return (
    <article className="row">
      <div>
        <strong>{title}</strong>
        {sub && <small>{sub}</small>}
      </div>
      <div className="actions">
        {status && <Badge s={status} />} {children}
      </div>
    </article>
  );
}
export function Btn({ children, onClick, primary = false, ...props }) {
  return (
    <button
      type="button"
      className={primary ? "primary" : "minor"}
      onClick={onClick}
      {...props}
    >
      {children}
    </button>
  );
}
export function Fields({ fields, submit, onSubmit, initial = {}, after }) {
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm({ defaultValues: initial });
  const [failure, setFailure] = useState("");
  const run = async (raw) => {
    setFailure("");
    const values = {};
    for (const field of fields) {
      let v = raw[field.key];
      if (v == null || v === "") {
        if (!field.optional && field.type !== "checkbox") {
          setError(field.key, { message: "Заполните поле" });
          return;
        }
        continue;
      }
      if (field.type === "email" && !yup.string().email().isValidSync(v)) {
        setError(field.key, { message: "Проверьте адрес почты" });
        return;
      }
      values[field.key] =
        field.type === "number"
          ? Number(v)
          : field.type === "datetime-local"
            ? new Date(v).toISOString()
            : v;
    }
    try {
      await onSubmit(values);
    } catch (e) {
      setFailure(e.message);
    }
  };
  return (
    <form className="fields" onSubmit={handleSubmit(run)}>
      {fields.map((field) => (
        <label key={field.key}>
          {field.label}
          {field.type === "select" ? (
            <select
              aria-label={field.label}
              {...register(field.key)}
              required={!field.optional}
            >
              <option value="">Выберите…</option>
              {field.options.map(([v, l]) => (
                <option key={v} value={v}>
                  {l}
                </option>
              ))}
            </select>
          ) : field.type === "textarea" ? (
            <textarea
              {...register(field.key)}
              required={!field.optional}
              rows="3"
            />
          ) : (
            <input
              {...register(field.key)}
              type={field.type}
              required={!field.optional}
              min={field.min}
              max={field.max}
              step={field.step}
              minLength={field.minLength}
              maxLength={field.maxLength}
              pattern={field.pattern}
              autoComplete={field.autoComplete}
            />
          )}{" "}
          {errors[field.key] && (
            <small className="err">{errors[field.key].message}</small>
          )}
        </label>
      ))}
      {failure && (
        <p className="err" role="alert">
          {failure}
        </p>
      )}
      {after}
      <button className="primary" disabled={isSubmitting}>
        {isSubmitting ? "Сохранение…" : submit}
      </button>
    </form>
  );
}
export function Modal({ title, onClose, children }) {
  return (
    <Dialog
      open
      onClose={onClose}
      fullWidth
      maxWidth="sm"
      aria-labelledby="dialog-title"
    >
      <DialogTitle id="dialog-title">
        {title}
        <button className="icon" aria-label="Закрыть" onClick={onClose}>
          <X size={19} />
        </button>
      </DialogTitle>
      <DialogContent>{children}</DialogContent>
    </Dialog>
  );
}
export function Section({ title, action, children }) {
  return (
    <section className="section">
      <div className="sectionHead">
        <h2>{title}</h2>
        {action}
      </div>
      {children}
    </section>
  );
}
