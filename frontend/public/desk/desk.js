"use strict";
const $ = selector => document.querySelector(selector);
const roles = {ADMIN:"Администратор", MANAGER:"Менеджер", SPECIALIST:"Специалист", CLIENT:"Клиент"};
const statusNames = {
 NEW:"Новая", CONFIRMED:"Подтверждена", CREATED:"Создан", NOT_STARTED:"К выполнению",
 IN_PROGRESS:"В работе", WAITING_PARTS:"Ожидание деталей", READY:"К выдаче",
 CLOSED:"Закрыт", DONE:"Завершено", REJECTED:"Отклонено", CANCELLED:"Отменено",
 REQUESTED:"Запрос", ORDERED:"Заказано", RECEIVED:"Получено", OPEN:"Открыта", FINISHED:"Завершена"
};
const sections = {
 users:"Пользователи", services:"Услуги", "spare-parts":"Запчасти", audit:"Журнал операций",
 appointments:"Записи", "work-orders":"Заказ-наряды", "specialist/schedule":"Смены",
 consultations:"Консультации", messages:"Сообщения"
};
const menus = {
 ADMIN:["users","services","spare-parts","appointments","work-orders","audit"],
 MANAGER:["appointments","work-orders","specialist/schedule","spare-parts","consultations","messages"],
 SPECIALIST:["work-orders","appointments","specialist/schedule","consultations","messages"]
};
let session, section, data = {}, selected, version = 0, pending = false, timer;
const money = value => Number(value).toLocaleString("ru-RU") + " ₽";
const date = value => new Date(value).toLocaleString("ru-RU",{dateStyle:"short",timeStyle:"short"});
const state = obj => statusNames[obj.status] || obj.status;
function add(parent, tag, text, cls=""){
 const el = document.createElement(tag);
 el.className = cls;
 if(text != null) el.textContent = text;
 parent.append(el);
 return el;
}
function button(parent, text, action, primary=false){
 const b = add(parent,"button",text,primary?"primary":"");
 b.type = "button";
 b.onclick = action;
 return b;
}
function notify(text){
 clearTimeout(timer);
 $("#notice").textContent = text;
 $("#notice").hidden = false;
 timer = setTimeout(()=>$("#notice").hidden=true,5500);
}
function logout(){
 version++;
 session = null;
 data = {};
 selected = null;
 $("dialog").close();
 $("#workspace").hidden = true;
 $("#login").hidden = false;
 $("#auth").reset();
 for(const target of ["#list","article","#fields","nav","#create"]) $(target).replaceChildren();
}
async function request(path,method="GET",body,retry=true){
 const current = session;
 const headers = {"Content-Type":"application/json"};
 if(current && !["auth/login","auth/refresh"].includes(path)) headers.Authorization="Bearer "+current.access_token;
 const response = await fetch("/api/"+path,{method,headers,body:JSON.stringify(body),signal:AbortSignal.timeout(18000)});
 const result = await response.json().catch(()=>null);
 if(current!==session) throw Error("Сеанс изменён");
 if(response.status===401 && current){
  if(retry && path!=="auth/refresh"){
   current.renewal ??= request("auth/refresh","POST",{refresh_token:current.refresh_token},false)
    .then(tokens=>Object.assign(current,tokens)).finally(()=>delete current.renewal);
   await current.renewal;
   return request(path,method,body,false);
  }
  logout();
  notify("Сеанс истёк. Войдите снова.");
 }
 if(!response.ok || result===null) throw Error(result?.error || "Ошибка сервера HTTP "+response.status);
 return result;
}
function form(title,fields,save,forced=false){
 const dialog = $("dialog");
 const area = $("#fields");
 area.replaceChildren();
 $("#edit h2").textContent = title;
 $("#edit p").textContent="";
 for(const [key,label,type="text",value=""] of fields){
  const wrap=add(area,"label",label);
  const choices=typeof type==="object";
  const input=add(wrap,choices?"select":"input");
  if(choices){
   for(const [id,name] of Object.entries(type)) input.add(new Option(name,id));
  } else input.type=type;
  input.name=key;
  input.required=!["note","descriptionOptional"].includes(key);
  if(type==="number"){
   input.min=key==="price"?"0":"1";
   input.step=key==="price"?"0.01":"1";
  }
  if(value!=="") input.value=value;
 }
 dialog.oncancel=e=>{if(pending)e.preventDefault()};
 $("#cancel").onclick=()=>dialog.close();
 dialog.onclose=()=>{
  area.replaceChildren();
  $("#edit").onsubmit=null;
  if(forced && session?.must_change_password) logout();
 };
 $("#edit").onsubmit=async e=>{
  e.preventDefault();
  if(pending)return;
  pending=true;
  const submit=$("#edit .primary");
  submit.disabled=$("#cancel").disabled=true;
  try{
   const values=Object.fromEntries(new FormData(e.target));
   for(const input of area.querySelectorAll("input[type=number]")) values[input.name]=input.valueAsNumber;
   await save(values);
   dialog.close();
   if(forced){
    logout();
    notify("Пароль изменён. Войдите снова.");
   }else{
    notify("Сохранено");
    await load();
   }
  }catch(err){
   $("#edit p").textContent=err.message;
  }finally{
   pending=false;
   submit.disabled=$("#cancel").disabled=false;
  }
 };
 dialog.showModal();
}
$("#auth").onsubmit=async e=>{
 e.preventDefault();
 const b=$("#auth button");
 b.disabled=true;
 try{
  const creds=Object.fromEntries(new FormData(e.target));
  const result=await request("auth/login","POST",creds);
  if(!menus[result.role]) throw Error("Используйте учётную запись сотрудника");
  session=result;
  $("#auth").reset();
  if(result.must_change_password){
   form("Смените временный пароль",[["new_password","Новый пароль","password"]],v=>
    request("auth/password","POST",{old_password:creds.password,...v}),true);
   return;
  }
  const me=await request("users/me");
  $("#person").textContent=me.full_name;
  $("#role").textContent=roles[session.role];
  $("#login").hidden=true;
  $("#workspace").hidden=false;
  for(const key of menus[session.role]) button($("nav"),sections[key],()=>openPage(key)).dataset.page=key;
  openPage(menus[session.role][0]);
 }catch(err){session=null;notify(err.message)}
 finally{b.disabled=false}
};
$("#leave").onclick=logout;
$("#reload").onclick=()=>load();
$("#find").oninput=render;
function openPage(key){
 section=key;
 selected=null;
 data={};
 $("#find").value="";
 $("#title").textContent=sections[key];
 for(const b of document.querySelectorAll("nav button")) b.classList.toggle("active",b.dataset.page===key);
 load();
}
async function load(){
 const seq=++version;
 const needs={
  appointments:["cars","services"],"work-orders":["cars","spare-parts"],
  "specialist/schedule":["users"],consultations:["contacts"],messages:["contacts"],audit:["users"]
 };
 $("#reload").disabled=true;
 $("#create").replaceChildren();
 $("article").replaceChildren();
 $("#list").textContent="Загрузка…";
 $("#counter").textContent="";
 try{
  const keys=[section,...(needs[section]||[])];
  const rows=await Promise.all(keys.map(async key=>[key,await request(key)]));
  if(seq!==version)return;
  data=Object.fromEntries(rows);
  render();
 }catch(err){
  if(seq===version){
   data={};
   $("#list").textContent="Ошибка загрузки. Нажмите «Обновить».";
   notify(err.message);
  }
 }finally{if(seq===version)$("#reload").disabled=false}
}
function staffName(id){
 return (data.contacts||data.users||[]).find(x=>x.id===id)?.full_name || (id===session.id?"Я":id||"Система");
}
function car(id){
 const c=data.cars.find(c=>c.id===id);
 return c?[c.brand,c.model,c.plate].join(" "):id;
}
function summary(x){
 switch(section){
  case "users": return [x.full_name,[roles[x.role],x.email,x.is_active?"Активен":"Отключён"].join(" · ")];
  case "services": return [x.name,x.duration_minutes+" мин · "+money(x.price)];
  case "spare-parts": return [x.name,x.article+" · "+money(x.price)];
  case "appointments": return [car(x.car_id),date(x.starts_at)+" · "+state(x)];
  case "work-orders": return [car(x.car_id),state(x)+" · "+money(x.total)+" · "+date(x.created_at)];
  case "specialist/schedule": return [staffName(x.specialist_id),date(x.starts_at)+" — "+date(x.ends_at)];
  case "audit": return [x.action,staffName(x.actor_id)+" · "+date(x.created_at)];
  case "consultations": return [staffName(x.client_id)+" / "+staffName(x.specialist_id),state(x)+" · "+date(x.requested_at)];
  case "messages":return [staffName(x.sender_id)+" → "+staffName(x.receiver_id),date(x.sent_at)+" · "+x.body];
 }
}
function render(){
 if(!data[section])return;
 const query=$("#find").value.toLowerCase().trim();
 const items=data[section].filter(x=>summary(x).join(" ").toLowerCase().includes(query));
 $("#counter").textContent=items.length+" из "+data[section].length;
 const list=$("#list"), detail=$("article"), create=$("#create");
 for(const el of [list,detail,create])el.replaceChildren();
 if(["users","services","spare-parts","specialist/schedule"].includes(section))
  button(create,"+ Добавить",()=>editor(),true);
 if(!items.length){add(list,"p",query?"Совпадений нет":"Список пуст");return}
 const current=items.find(x=>x.id===selected)||items[0];
 selected=current.id;
 for(const x of items){
  const [title,sub]=summary(x);
  const b=button(list,title,()=>{selected=x.id;render()});
  add(b,"small",sub);
  b.classList.toggle("selected",x===current);
 }
 const [title,sub]=summary(current);
 add(detail,"h2",title);
 add(detail,"p",sub);
 actions(detail,current);
}
function editor(x){
 const key=section;
 const path=key+(x?"/"+x.id:"");
 const active=["is_active","Состояние",{yes:"Активно",no:"Отключено"},x?.is_active?"yes":"no"];
 const fields=[];
 if(key==="users"){
  fields.push(["full_name","Имя","text",x?.full_name],["phone","Телефон","tel",x?.phone],
    ["role","Роль",roles,x?.role||"SPECIALIST"]);
  if(x)fields.push(active);
  else fields.push(["email","Почта","email"],["password","Временный пароль","password"]);
 }else if(key==="specialist/schedule"){
  if(session.role==="MANAGER"&&!x){
   const people=data.users.filter(u=>u.is_active&&u.role==="SPECIALIST");
   fields.push(["specialist_id","Специалист",Object.fromEntries(people.map(u=>[u.id,u.full_name]))]);
  }
  for(const [field,title] of [["starts_at","Начало"],["ends_at","Конец"]]){
   let value="";
   if(x){
    const time=new Date(x[field]);
    value=new Date(+time-time.getTimezoneOffset()*60000).toISOString().slice(0,16);
   }
   fields.push([field,title,"datetime-local",value]);
  }
 }else{
  fields.push(["name","Название","text",x?.name],["price","Цена, ₽","number",x?.price]);
  if(key==="services") fields.push(["descriptionOptional","Описание","text",x?.description],["duration_minutes","Длительность, мин","number",x?.duration_minutes]);
  else fields.push(["article","Артикул","text",x?.article]);
  if(x)fields.push(active);
 }
 form((x?"Изменить · ":"Добавить · ")+sections[key],fields,v=>{
  if("is_active" in v)v.is_active=v.is_active==="yes";
  if("descriptionOptional" in v){v.description=v.descriptionOptional;delete v.descriptionOptional}
  if(v.starts_at){
   v.starts_at=new Date(v.starts_at).toISOString();
   v.ends_at=new Date(v.ends_at).toISOString();
  }
  return request(path,x?(["users","specialist/schedule"].includes(key)?"PATCH":"PUT"):"POST",v);
 });
}
function actions(area,x){
 const path=section+"/"+x.id;
 const manager=session.role==="MANAGER", tech=session.role==="SPECIALIST";
 function change(parent,label,url,body,fields=[],method="PATCH"){
  button(parent,label,()=>form(label,fields,v=>request(url,method,body===null?undefined:{...body,...v})));
 }
 const row=add(area,"div",null,"row");
 if(["users","services","spare-parts","specialist/schedule"].includes(section)){
  if(x.phone)add(area,"p",x.phone);
  if(x.description)add(area,"p",x.description);
  if(x.is_active===false)add(area,"p","Отключено");
  button(row,"Изменить",()=>editor(x));
  if(x.starts_at)change(row,"Удалить смену",path,null,[],"DELETE");
 }
 if(section==="audit")add(area,"p",[x.target_type,x.target_id].filter(Boolean).join(" · "));
 if(section==="appointments"){
  add(area,"h3",data.services.find(s=>s.id===x.service_id)?.name||"Услуга");
  add(area,"p",x.comment);
  if(x.rejection_reason)add(area,"p",x.rejection_reason);
  if(manager&&x.status==="NEW"){
   change(row,"Подтвердить запись",path,{action:"confirm"});
   change(row,"Отклонить",path,{action:"reject"},[["rejection_reason","Причина"]]);
  }
 }
 if(section==="work-orders"){
  const live=["CREATED","IN_PROGRESS","WAITING_PARTS"].includes(x.status);
  add(area,"p",x.specialist_name);
  add(area,"h3","Работы");
  for(const work of x.works||[]){
   const item=add(area,"div",null,"item");
   add(item,"strong",work.description+" · "+money(work.price));
   add(item,"p",[state(work),work.note].filter(Boolean).join(" · "));
   if(tech&&live&&x.status!=="WAITING_PARTS"&&work.status!=="DONE"){
    const start=work.status==="NOT_STARTED";
    change(item,start?"Начать работу":"Завершить работу","specialist/works/"+work.id,
     {status:start?"IN_PROGRESS":"DONE"},[["note","Примечание","text",work.note]]);
   }
  }
  if(manager&&live)change(area,"Добавить работу",path+"/works",{},[["description","Работа"],["price","Цена, ₽","number"]],"POST");
  add(area,"h3","Запчасти");
  for(const part of x.parts||[]){
   add(area,"p",part.name+" × "+part.quantity+" · "+money(part.quantity*part.unit_price)+" · "+state(part));
   if(manager&&["REQUESTED","ORDERED"].includes(part.status)){
    const url="spare-parts/orders/"+part.id;
    const ordered=part.status==="ORDERED";
    change(area,ordered?"Получено":"Заказано",url,{status:ordered?"RECEIVED":"ORDERED"});
    change(area,"Отменить заказ",url,{status:"CANCELLED"});
   }
  }
  if((manager||tech)&&["IN_PROGRESS","WAITING_PARTS"].includes(x.status)){
   const parts=data["spare-parts"].filter(p=>p.is_active);
   if(parts.length)change(area,"Запросить деталь","spare-parts/orders",{work_order_id:x.id},
    [["spare_part_id","Деталь",Object.fromEntries(parts.map(p=>[p.id,p.name+" · "+p.article]))],["quantity","Количество","number",1]],"POST");
   else add(area,"p","В справочнике нет активных деталей");
   const waiting=x.status==="WAITING_PARTS";
   change(row,waiting?"Возобновить":"Ожидать детали",path,{status:waiting?"IN_PROGRESS":"WAITING_PARTS"});
   if(manager&&!waiting)change(row,"Готов к выдаче",path,{status:"READY"});
  }
  if(manager&&x.status==="READY")change(row,"Выдать автомобиль",path,{status:"CLOSED"});
 }
 if(section==="consultations"&&tech){
  if(x.status==="REQUESTED"){
   change(row,"Принять",path+"/decision",{accept:true});
   change(row,"Отклонить",path+"/decision",{accept:false});
  }
  if(x.status==="OPEN"){
   change(row,"Написать клиенту","messages",{consultation_id:x.id,receiver_id:x.client_id},[["body","Сообщение"]],"POST");
   change(row,"Завершить консультацию",path+"/finish",null);
  }
 }
 if(section==="messages"&&x.receiver_id===session.id){
  if(!x.read_at)change(row,"Прочитано",path+"/read",null);
  const links={receiver_id:x.sender_id};
  for(const key of ["consultation_id","appointment_id","work_order_id"])if(x[key])links[key]=x[key];
  change(row,"Ответить","messages",links,[["body","Ответ"]],"POST");
 }
}
