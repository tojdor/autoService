import axios from "axios";
const http = axios.create({ baseURL: "/api", timeout: 18000 });
const key = "pochinim.v2.session";
export function session() {
  try {
    return JSON.parse(sessionStorage.getItem(key));
  } catch {
    return null;
  }
}
export function save(value) {
  if (value) sessionStorage.setItem(key, JSON.stringify(value));
  else sessionStorage.removeItem(key);
}
let renewal;
export async function api(path, method = "GET", data) {
  const current = session();
  const send = (token) =>
    http.request({
      url: path,
      method,
      data,
      headers: token ? { Authorization: "Bearer " + token } : {},
    });
  try {
    return (await send(current?.access_token)).data;
  } catch (error) {
    if (
      error.response?.status === 401 &&
      current &&
      (!path.startsWith("/auth/") || path === "/auth/password")
    ) {
      const refresh = current.refresh_token;
      renewal ||= http
        .post("/auth/refresh", { refresh_token: refresh })
        .then((r) => {
          if (session()?.refresh_token !== refresh)
            throw new Error("Сеанс изменён");
          save(r.data);
          return r.data;
        })
        .finally(() => {
          renewal = null;
        });
      let fresh;
      try {
        fresh = await renewal;
      } catch (e) {
        if (
          session()?.refresh_token === refresh &&
          e.response?.status === 401
        ) {
          save(null);
          window.dispatchEvent(new Event("signedout"));
        }
        throw new Error("Не удалось обновить сеанс. Повторите вход.");
      }
      try {
        return (await send(fresh.access_token)).data;
      } catch (next) {
        error = next;
      }
    }
    throw new Error(
      error.response?.data?.error ||
        (error.response?.status === 429
          ? "Слишком много попыток. Подождите минуту."
          : "Сервер недоступен. Проверьте соединение."),
    );
  }
}
