"use client";
import { useEffect, useRef, useState } from "react";

type Attribution = { utm_source:string; utm_medium:string; utm_campaign:string; utm_content:string; utm_term:string };
const keys: (keyof Attribution)[] = ["utm_source","utm_medium","utm_campaign","utm_content","utm_term"];
const blank: Attribution = {utm_source:"",utm_medium:"",utm_campaign:"",utm_content:"",utm_term:""};
declare global { interface Window { dataLayer?: Record<string,unknown>[] } }
export default function LeadForm() {
 const [utm,setUtm]=useState<Attribution>(blank),[ready,setReady]=useState(false),[name,setName]=useState(""),[whatsapp,setWhatsapp]=useState(""),[busy,setBusy]=useState(false),[error,setError]=useState(""),[success,setSuccess]=useState(false);
 const started=useRef(false);
 useEffect(()=>{
  const params=new URLSearchParams(window.location.search);
  let saved:Attribution|null=null;
  try { const raw=sessionStorage.getItem("campaign_utm"); if(raw) saved=JSON.parse(raw) as Attribution; } catch { /* ignore storage restrictions */ }
  const hasCampaignParams=keys.some(key=>params.has(key));
  const next={...blank};
  for(const key of keys) next[key]=(hasCampaignParams?(params.get(key)||""):(saved?.[key]||"")).slice(0,120);
  try { sessionStorage.setItem("campaign_utm",JSON.stringify(next)); } catch { /* no storage */ }
  setUtm(next);setReady(true);
 },[]);
 function start(){ if(started.current)return; started.current=true;window.dataLayer=window.dataLayer||[];window.dataLayer.push({event:"form_start",campaign:utm.utm_campaign||"demo_kemitraan"}); }
 async function submit(e:React.FormEvent){e.preventDefault();if(!ready)return;setBusy(true);setError("");try{
  const res=await fetch("/api/leads",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({name,whatsapp,...utm})});
  const data=await res.json();if(!res.ok)throw new Error(data.error||"Gagal mengirim formulir.");
  window.dataLayer=window.dataLayer||[];window.dataLayer.push({event:"lead_submit_success",campaign:utm.utm_campaign||"demo_kemitraan"});setSuccess(true);
 }catch(err){setError(err instanceof Error?err.message:"Gagal mengirim formulir.")}finally{setBusy(false)}}
 if(success)return <div className="mt-8 rounded-2xl bg-lime/60 p-6" role="status"><div className="text-3xl">✓</div><h3 className="mt-3 text-xl font-bold">Terima kasih!</h3><p className="mt-2 text-sm leading-relaxed">Tim kemitraan kami akan menghubungi Anda melalui WhatsApp.</p></div>;
 return <form onSubmit={submit} className="mt-8 space-y-5">
  <label className="block text-sm font-semibold">Nama lengkap<input required minLength={2} maxLength={100} value={name} onFocus={start} onChange={e=>setName(e.target.value)} placeholder="Contoh: Nadia Putri" className="mt-2 block w-full rounded-xl border border-ink/15 bg-white px-4 py-4 font-normal outline-none focus:border-forest focus:ring-2 focus:ring-lime/70"/></label>
  <label className="block text-sm font-semibold">Nomor WhatsApp<input required type="tel" inputMode="tel" value={whatsapp} onFocus={start} onChange={e=>setWhatsapp(e.target.value)} placeholder="08xxxxxxxxxx" className="mt-2 block w-full rounded-xl border border-ink/15 bg-white px-4 py-4 font-normal outline-none focus:border-forest focus:ring-2 focus:ring-lime/70"/></label>
  {error&&<p role="alert" className="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</p>}
  <button disabled={busy||!ready} className="w-full rounded-xl bg-lime px-5 py-4 text-sm font-bold text-ink transition hover:bg-[#c2df4e] disabled:opacity-60">{busy?"Mengirim...":"Minta konsultasi gratis →"}</button>
  <p className="text-xs leading-relaxed text-ink/50">Dengan mengirim formulir, Anda setuju dihubungi tim Kopi Reka melalui WhatsApp. Situs ini merupakan demo portofolio dengan data fiktif.</p>
 </form>;
}
