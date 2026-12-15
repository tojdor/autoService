import React, { useState } from "react";
import { CalendarDays, ChevronLeft, ChevronRight, Clock3, Plus, Wrench } from "lucide-react";
import { Badge, Btn, Empty, local, when } from "./ui";

const hour = 3600000;
const clock = value => new Date(value).toLocaleTimeString("ru-RU", {hour:"2-digit",minute:"2-digit"});
const stamp = value => new Date(value).getTime();
const dayKey = value => local(value).slice(0,10);

function blocksFor(shifts, visits, start, end) {
  const blocks = visits.map(a => ({start:stamp(a.starts_at), end:stamp(a.ends_at), visit:a}));
  for (const shift of shifts) {
    let cursor = Math.max(start, stamp(shift.starts_at), Date.now());
    const stop = Math.min(end, stamp(shift.ends_at));
    for (const visit of visits) {
      const left = stamp(visit.starts_at), right = stamp(visit.ends_at);
      if (cursor < Math.min(left,stop)) blocks.push({start:cursor, end:Math.min(left,stop)});
      cursor = Math.max(cursor, right);
    }
    if (cursor < stop) blocks.push({start:cursor,end:stop});
  }
  return blocks;
}

export function DayBoard({ctx:c}) {
  const [day,setDay] = useState(dayKey(new Date()));
  const midnight = new Date(day+"T00:00:00");
  const tomorrow = new Date(midnight);
  tomorrow.setDate(tomorrow.getDate()+1);
  const inDay = x => stamp(x.starts_at)<+tomorrow && stamp(x.ends_at)>+midnight;
  const shifts = c.d.shifts.filter(inDay);
  const visits = c.d.apps.filter(a => inDay(a) && !["CANCELLED","REJECTED"].includes(a.status))
    .sort((a,b)=>stamp(a.starts_at)-stamp(b.starts_at));
  const intervals = [...shifts,...visits];
  const ids = [...new Set(intervals.map(x=>x.specialist_id))];
  const start = Math.max(+midnight, Math.floor(Math.min(stamp(day+"T08:00:00"),...intervals.map(x=>stamp(x.starts_at)))/hour)*hour);
  const end = Math.min(+tomorrow, Math.ceil(Math.max(stamp(day+"T18:00:00"),...intervals.map(x=>stamp(x.ends_at)))/hour)*hour);
  const hours = Array.from({length:Math.ceil((end-start)/hour)},(_,i)=>start+i*hour);
  const move = offset => {const date=new Date(midnight);date.setDate(date.getDate()+offset);setDay(dayKey(date))};
  const manager=c.role==="MANAGER";
  function inspect(a) {
    c.setModal({title:c.car(a.car_id), view:<div className="visitDetail"><Badge s={a.status}/><h3>{c.service(a.service_id)}</h3><p>{when(a.starts_at)} — {clock(a.ends_at)}</p><p>Мастер · {c.name(a.specialist_id)}</p>{a.comment && <p>{a.comment}</p>}
    {manager && ["NEW","CONFIRMED"].includes(a.status) && <div className="actions">
    {a.status==="NEW" && <Btn primary onClick={()=>c.ask("Подтвердить запись и открыть наряд?","/appointments/"+a.id,"PATCH",{action:"confirm"})}>Подтвердить</Btn>}
    <Btn onClick={()=>c.openBook(a)}>Перенести</Btn></div>}</div>});
  }
  return <section className="planner" aria-label="Расписание по мастерам">
    <div className="boardTools"><div className="dateGroup">
    <button className="icon" aria-label="Предыдущий день" onClick={()=>move(-1)}><ChevronLeft size={19}/></button>
    <label className="dateControl"><CalendarDays size={18}/><input type="date" aria-label="Дата расписания" value={day} onChange={e=>e.target.value && setDay(e.target.value)}/></label>
    <button className="icon" aria-label="Следующий день" onClick={()=>move(1)}><ChevronRight size={19}/></button></div>
    {day!==dayKey(new Date()) && <Btn onClick={()=>setDay(dayKey(new Date()))}>Сегодня</Btn>}
    {manager && <Btn primary onClick={()=>c.openBook(null,{start:midnight})}><Plus size={17}/>Запись</Btn>}</div>
    <div className="daySummary"><div><CalendarDays/><b>{visits.length}</b><small>Записей на день</small></div>
    <div><Wrench/><b>{new Set(shifts.map(x=>x.specialist_id)).size}</b><small>Мастеров в смене</small></div>
    <div><Clock3/><b>{visits.filter(x=>x.status==="IN_PROGRESS").length}</b><small>В работе</small></div></div>
    <div className="boardFrame"><div className="frameTitle"><h2>Загрузка мастеров</h2><small>{midnight.toLocaleDateString("ru-RU",{weekday:"long",day:"numeric",month:"long"})}</small></div>
    {!ids.length?<Empty>На этот день смен и записей пока нет. Добавьте смену ниже или выберите другую дату.</Empty>:
    <div className="boardScroll" tabIndex="0" aria-label="Шкала времени с горизонтальной прокруткой"><div className="boardGrid" style={{minWidth:135+hours.length*100}}>
    <div className="boardRow"><b className="laneName">Мастер</b><div className="ticks">{hours.map(t=><span key={t}>{clock(t)}</span>)}</div></div>
    {ids.map(id=><div className="boardRow" key={id}><b className="laneName"><Wrench size={15}/>{c.name(id)}</b><div className="track" style={{backgroundSize:100/hours.length+"% 100%"}}>
    {blocksFor(shifts.filter(x=>x.specialist_id===id),visits.filter(x=>x.specialist_id===id),start,end).map((block,i)=>{
      const left=Math.max(start,block.start),right=Math.min(end,block.end);
      if(right<=left)return null;
      const a=block.visit, target=new Date(Math.ceil(left/900000)*900000);
      if(!a && (+target>=right || !manager))return null;
      const title=a?c.car(a.car_id)+" · "+c.service(a.service_id):"Записать к мастеру "+c.name(id);
      return <button key={i} className={"timeBlock "+(a?"occupied "+a.status:"free")} style={{left:(left-start)/(end-start)*100+"%",width:"calc("+((right-left)/(end-start)*100)+"% - 3px)"}} title={title+" · "+clock(left)+"–"+clock(right)} onClick={()=>a?inspect(a):c.openBook(null,{start:target,specialist:id})}>{a?<><small>{clock(block.start)}–{clock(block.end)}</small><strong>{c.car(a.car_id)}</strong><span>{c.service(a.service_id)}</span></>:<>＋ Запись</>}</button>
    })}</div></div>)}</div></div>}</div></section>;
}
