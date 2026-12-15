"""Run against a disposable database with a fresh bootstrap admin. Uses stdlib only."""
import concurrent.futures
import datetime as dt
import json
import os
import uuid
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import Request, urlopen

base = os.getenv("BASE_URL", "http://127.0.0.1:8080").rstrip("/")
tag = uuid.uuid4().hex[:12]
secret = "Example-" + uuid.uuid4().hex



def call(method, path, payload=None, token=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = Request(base + path, method=method, headers=headers,
                  data=None if payload is None else json.dumps(payload).encode())
    try:
        response = urlopen(req, timeout=15)
    except HTTPError as error:
        response = error
    with response:
        result = json.load(response)
        assert response.status == expected, (method, path, response.status, result)
    return result


def api(method, path, *args, **kwargs):
    return call(method, "/api" + path, *args, **kwargs)


def login(email, password):
    return api("POST", "/auth/login", {"email": email, "password": password})


def change(email, initial):
    old = login(email, initial)["access_token"]
    api("GET", "/users/me", token=old, expected=403)
    api("POST", "/auth/password", {"old_password": initial, "new_password": secret}, old)
    api("GET", "/users/me", token=old, expected=401)
    return login(email, secret)["access_token"]


def person(role, admin=None):
    email = role.lower() + uuid.uuid4().hex[:10] + "@example.test"
    payload = dict(email=email, password="Initial-" + tag, phone="+79990000000", full_name="Demo " + role, role=role)
    new = api("POST", "/users" if admin else "/auth/register", payload, admin)
    token = change(email, payload["password"]) if admin else login(email, payload["password"])["access_token"]
    return new["id"], token


assert call("GET", "/health")["status"] == "ok"
admin = change(os.environ["ADMIN_EMAIL"], os.environ["ADMIN_PASSWORD"])
mid, manager = person("MANAGER", admin)
sid, spec = person("SPECIALIST", admin)
cid, client = person("CLIENT")
outsider_id, outsider = person("CLIENT")
fresh = login(os.environ["ADMIN_EMAIL"], secret)
assert api("POST","/auth/refresh",dict(refresh_token=fresh["refresh_token"]))["role"] == "ADMIN"
api("POST", "/auth/register", dict(role="ADMIN"), expected=403)
api("GET", "/users", expected=401)
api("GET", "/audit", token=client, expected=403)
car = api("POST", "/cars", dict(brand="Lada", model="Vesta", production_year=2021, plate=tag, vin="XTA000000" + str(uuid.uuid4().int % 100000000).zfill(8)), client)["id"]
service = api("POST", "/services", dict(name="Диагностика " + tag, price=1500, duration_minutes=60), admin)["id"]
start = dt.datetime.now(dt.timezone.utc).replace(minute=0, second=0, microsecond=0) + dt.timedelta(days=7)
end = start + dt.timedelta(hours=4)
shift = api("POST", "/specialist/schedule", dict(specialist_id=sid, starts_at=start.isoformat(), ends_at=end.isoformat()), manager)["id"]
free = api("GET", "/availability?" + urlencode(dict(service_id=service, starts_at=start.isoformat())), token=client)
assert any(slot["specialist_id"] == sid for slot in free)
slots = api("GET","/availability/slots?" + urlencode({"service_id": service, "from": start.isoformat()}),token=client)
assert any(slot["specialist_id"] == sid for slot in slots)
payload = dict(car_id=car, service_id=service, specialist_id=sid, starts_at=start.isoformat())
api("POST", "/appointments", payload, outsider, expected=404)


assert any(x["id"] == car for x in api("GET", "/cars?client_id=" + cid, token=manager))
first = api("POST", "/appointments", payload, manager)["id"]
api("PATCH", "/appointments/" + first, {"action":"reject"}, manager, expected=400)
api("PATCH", "/appointments/" + first, {"action":"reject","rejection_reason":"Перенос приёмки"}, manager)
assert api("GET", "/appointments/"+first, token=client)["status"]=="REJECTED"
assert not api("GET", "/cars?client_id="+cid, token=outsider)


def attempt(_):
    try:
        return api("POST", "/appointments", payload, client)["id"]
    except AssertionError as error:
        assert error.args[0][2] == 409, error
        return None


with concurrent.futures.ThreadPoolExecutor(2) as pool:
    winners = [item for item in pool.map(attempt, range(2)) if item]
assert len(winners) == 1
aid = winners[0]
api("GET", "/appointments/" + aid, token=outsider, expected=404)
api("DELETE", "/specialist/schedule/" + shift, token=manager, expected=409)
api("PATCH","/specialist/schedule/"+shift,dict(starts_at=(start+dt.timedelta(hours=1)).isoformat(),ends_at=end.isoformat()),manager,expected=409)
api("PATCH","/specialist/schedule/"+shift,dict(starts_at=start.isoformat(),ends_at=(end+dt.timedelta(hours=1)).isoformat()),manager)
api("PATCH","/users/"+sid,dict(role="MANAGER"),admin,expected=409)
api("PATCH", "/appointments/" + aid, dict(action="confirm"), client, expected=403)
api("PATCH", "/appointments/" + aid, dict(action="reschedule", starts_at=(start + dt.timedelta(minutes=30)).isoformat()), client)
api("PATCH", "/appointments/" + aid, dict(action="confirm"), manager)
order = api("POST", "/work-orders", dict(appointment_id=aid), manager)["id"]
detail = "/work-orders/" + order
work = api("GET", detail, token=spec)["works"][0]["id"]
extra_work = api("POST",detail+"/works",dict(description="Контрольная проверка",price=0),manager)["id"]
api("PATCH","/specialist/works/"+extra_work,dict(status="IN_PROGRESS"),spec)
api("PATCH","/specialist/works/"+extra_work,dict(status="DONE",note="Проверено"),spec)
api("GET", detail, token=outsider, expected=404)
api("PATCH", "/specialist/works/" + work, dict(status="IN_PROGRESS"), spec)
api("PATCH", detail, dict(status="READY"), manager, expected=409)
part = api("POST", "/spare-parts", dict(name="Фильтр", article=tag, price=250), manager)["id"]
part_order = api("POST", "/spare-parts/orders", dict(work_order_id=order, spare_part_id=part, quantity=2), spec)["id"]
api("PATCH", detail, dict(status="WAITING_PARTS"), manager)
for status in ["ORDERED", "RECEIVED"]:
    api("PATCH", "/spare-parts/orders/" + part_order, dict(status=status), manager)
api("PATCH", detail, dict(status="IN_PROGRESS"), manager)
api("PATCH", "/specialist/works/" + work, dict(status="DONE"), spec)
for status in ["READY", "CLOSED"]:
    api("PATCH", detail, dict(status=status), manager)
assert api("GET", detail, token=client)["total"] == 2000
assert api("GET","/work-orders?car_id="+car,token=client)[0]["id"] == order
assert any(x["id"]==aid for x in api("GET","/appointments",token=spec))
assert any(x["id"]==work for x in api("GET","/specialist/works",token=spec))
assert any(x["id"]==shift for x in api("GET","/specialist/schedule",token=spec))
assert any(x["id"]==cid for x in api("GET","/users",token=manager))
assert any(x["id"]==service for x in api("GET","/services",token=client))
assert any(x["id"]==part for x in api("GET","/spare-parts",token=manager))
api("PUT","/services/"+service,dict(name="Диагностика "+tag,price=5555,duration_minutes=60),admin)
api("PUT","/spare-parts/"+part,dict(name="Фильтр",article=tag,price=999),admin)
assert api("GET", detail, token=client)["total"] == 2000
assert api("GET", "/appointments/" + aid, token=client)["status"] == "DONE"
history = api("GET", "/appointments/" + aid + "/history", token=client)
assert any(h["new_status"] == "CLOSED" and h["actor_id"] == mid for h in history)
assert api("GET", "/notifications", token=client)[0]["new_status"] == "CLOSED"
conv = api("POST", "/consultations", dict(specialist_id=sid), client)["id"]
api("PATCH", "/consultations/" + conv + "/decision", {"accept": True}, spec, expected=409)
now = dt.datetime.now(dt.timezone.utc)
api("POST", "/specialist/schedule", dict(starts_at=(now-dt.timedelta(hours=1)).isoformat(), ends_at=(now+dt.timedelta(hours=1)).isoformat()), spec)
api("PATCH", "/consultations/" + conv + "/decision", {"accept": True}, spec)
message = dict(receiver_id=sid, consultation_id=conv, body="Когда можно забрать машину?")
msg = api("POST", "/messages", message, client)["id"]
api("PATCH", "/messages/" + msg + "/read", token=spec)
assert api("GET", "/messages", token=client)[0]["read_at"]
api("PATCH", "/consultations/" + conv + "/finish", token=spec)
api("POST", "/messages", message, client, expected=409)
assert not api("GET", "/messages", token=outsider)
# A specialist can contact the manager about an assigned order.
api("POST","/messages",dict(receiver_id=mid,work_order_id=order,body="Готово"),spec)
assert any(x["id"]==mid for x in api("GET","/contacts",token=spec))
api("POST","/messages",dict(receiver_id=mid,work_order_id=order,body="Чужой наряд"),outsider,expected=404)

# Archived cars retain their repair history and cannot be booked again.
stored_car=api("GET","/cars",token=client)[0]
car_edit={key:stored_car[key] for key in ("brand","model","plate","vin","production_year")}
api("PUT","/cars/"+car,car_edit,client)
api("DELETE","/specialist/schedule/"+shift,token=manager)
api("DELETE","/cars/"+car,token=client)
assert api("GET","/cars",token=client)[0]["is_archived"]
api("POST","/appointments",payload,client,expected=409)
api("PATCH","/settings",dict(shop_name="Тестовый сервис"),admin)
assert api("GET","/settings",token=client)["shop_name"]=="Тестовый сервис"
assert any(x["id"]==conv for x in api("GET","/consultations",token=manager))
api("PATCH","/users/me",dict(full_name="Тест профиля"),client)
assert api("GET","/users/me",token=client)["full_name"]=="Тест профиля"
api("PATCH","/users/"+outsider_id,dict(is_active=False),admin)
api("GET","/users/me",token=outsider,expected=401)
assert any(x["action"]=="EDIT_USER" for x in api("GET","/audit",token=admin))
print("OK: booking race, access rules, repair, parts, handover, messages and consultation")
