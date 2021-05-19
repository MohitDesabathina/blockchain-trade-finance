import React,{useState,useEffect} from 'react'
import {createRoot} from 'react-dom/client'
const roles=['importer','issuer','adviser','carrier','exporter']
const steps={
 Requested:['issuer','issue','Issue credit'],Issued:['adviser','confirm','Confirm credit'],
 Confirmed:['carrier','ship','Create bill'],Shipped:['exporter','present','Transfer bill'],
 Discrepancy:['importer','waive','Waive difference'],Approved:['issuer','settle','Settle trade']
}
function actionable(f,role){
 if(f.Phase==='Presented')return (role==='issuer'&&!f.Issuer)||(role==='adviser'&&!f.Adviser)
 return steps[f.Phase]?.[0]===role
}
function Difference({file}){
 if(!file.Actual||file.Actual===file.Expected)return null
 const delta=file.Actual-file.Expected
 const disposition=file.Waived?'Waived':file.Phase==='Rejected'?'Rejected':file.Phase==='Shipped'?'Awaiting presentation':'Awaiting importer decision'
 return <aside className="difference">
   <b>{Math.abs(delta)} units {delta<0?'short':'over'} · {disposition}</b>
   <p>{file.Actual} shipped against {file.Expected} expected.
   {' '}{(100*Math.abs(delta)/file.Expected).toLocaleString(undefined,{maximumFractionDigits:3})}% of expected quantity.</p>
   <p>The credit remains {file.Amount.toLocaleString()} demo cents. A waiver leaves both bank approvals required.</p>
 </aside>
}
function App(){
 const [files,update]=useState([]),[id,select]=useState(''),[role,choose]=useState('importer')
 const [note,msg]=useState('Loading'),[busy,lock]=useState(true)
 const [amount,price]=useState(250050),[expected,units]=useState(100),[actual,load]=useState(98)
 const file=files.find(f=>f.ID===id)
 const next=file?.Phase==='Presented'?[(file.Issuer?'adviser':'issuer'),'approve','Approve documents']:steps[file?.Phase]
 const can=file&&actionable(file,role)
 const [query,search]=useState(''),[mode,filter]=useState('all'),[reject,setReject]=useState(false)
 const matches=files.filter(f=>(f.ID+' '+f.Bill).includes(query.trim().toUpperCase())&&
    (mode==='all'||(mode==='mine'?actionable(f,role):f.Phase==='Discrepancy')))
 function reset(){filter('all');search('');setReject(false)}
 const api=async(path,data)=>{
 const r=await fetch('/'+path,{method:'POST',headers:{'Content-Type':'application/json','X-Synthetic-Role':role},body:JSON.stringify(data)})
 if(!r.ok)throw Error('Rejected. Refresh and check the role, quantities and version.')
 return r.json()
 }
 async function run(op){
 lock(true)
 setReject(false)
 try{
 let result
 if(op){
 const c={Token:crypto.randomUUID(),Op:op,ID:id,Version:file?.Version}
 if(op==='open')Object.assign(c,{ID:'LC-'+crypto.randomUUID().slice(0,8).toUpperCase(),Version:0,Amount:amount,Quantity:expected})
 if(op==='ship')Object.assign(c,{Bill:'BL-'+id.slice(3),Quantity:actual})
 result=await api('act',c)
 reset()
 }
 const list=await api('history',{})
 update(list);select(result?.ID||id||list[0]?.ID||'')
 msg(result?result.Phase+' · Version '+result.Version:'Ready')
 }catch(e){msg(e.message)}
 finally{lock(false)}
 }
 useEffect(()=>{void run()},[])
 return <main><header><strong><i>≋</i> Quay</strong><span>SYNTHETIC TRADE · LOCAL LEDGER</span></header>
 <fieldset disabled={busy}><div className="top"><h1>Trade desk</h1>
 <label>Simulated role<select id="role" value={role} onChange={e=>{reset();choose(e.target.value)}}>{roles.map(r=><option key={r} value={r}>{r}</option>)}</select></label></div>
 <p className="intro">A letter of credit requires two bank approvals. All amounts are in demo cents.</p>
 <div className="grid"><section className="sidebar"><small>PORTFOLIO</small><h2>{files.length} trade{files.length===1?'':'s'}</h2>
 {files.length>0&&<>
 <label>Trade or bill<input type="search" maxLength={31} value={query} onChange={e=>{search(e.target.value);setReject(false)}}/></label>
 <label>Queue<select id="queue" value={mode} onChange={e=>{filter(e.target.value);setReject(false)}}>
 <option value="all">All trades</option><option value="mine">My actions</option><option value="exceptions">Discrepancies</option>
 </select></label>
 <p aria-live="polite">{matches.length} matches · {matches.reduce((a,f)=>a+BigInt(f.Amount),0n).toLocaleString()} demo cents</p>
 <label>Reference<select id="reference" value={matches.some(f=>f.ID===id)?id:''} onChange={e=>{select(e.target.value);setReject(false);msg('Ready')}}>
 <option value="" disabled>Choose a match</option>
 {matches.map(f=><option key={f.ID}>{f.ID}</option>)}</select></label>
 {(query||mode!=='all')&&<button className="alt" onClick={reset}>Reset queue</button>}
 </>}
 <button className="alt" onClick={()=>run()}>Refresh</button>
 {role==='importer'&&<><h2>New request</h2>
 <label>Amount in cents<input type="number" min="1" max="1000000000" value={amount||''} onChange={e=>price(+e.target.value)}/></label>
 <label>Expected units<input type="number" min="1" max="100000" value={expected||''} onChange={e=>units(+e.target.value)}/></label>
 <button id="open" onClick={()=>run('open')}>Request credit</button></>}
 <div role="status">{busy?'Working…':note}</div>
 </section>
 <section>{file&&!matches.includes(file)?<h2>{matches.length?'Choose a matching reference':'No trades match this queue'}</h2>:!file?<><h2>Start a letter of credit</h2><p>Choose importer and request credit. Then switch roles to review the shipment and complete settlement.</p></>:<>
 <small>{file.ID} · VERSION {file.Version}</small>
 <h2>{file.Phase==='Settled'?'Settlement report':file.Phase}</h2>
 <Difference file={file}/>
 <dl>{Object.entries({'Amount (cents)':file.Amount,'Expected units':file.Expected,'Shipped units':file.Actual||'Pending','Bill of lading':file.Bill||'Pending','Document holder':file.Holder||'Pending','Difference':file.Waived?'Waived':file.Actual&&file.Actual!==file.Expected?file.Actual-file.Expected:'—','Issuing bank':file.Issuer?'Approved':'—','Advising bank':file.Adviser?'Approved':'—'}).map(([k,v])=><React.Fragment key={k}><dt>{k}</dt><dd>{v}</dd></React.Fragment>)}</dl>
 {next&&(!can?<p>Switch to {next[0]} to continue.</p>:<>
 {file.Phase==='Confirmed'&&<label>Actual shipment units<input type="number" min="1" value={actual||''} onChange={e=>load(+e.target.value)}/></label>}
 {file.Phase==='Discrepancy'&&<p>Waiving keeps the original quantities. Rejection closes the trade and returns the bill to the exporter.</p>}
 <button onClick={()=>run(next[1])}>{next[2]}</button>
 {file.Phase==='Discrepancy'&&(!reject?<button className="alt" onClick={()=>setReject(true)}>Reject trade</button>:
 <div role="alert"><p>Close {file.ID} permanently and return {file.Bill}?</p>
 <button onClick={()=>setReject(false)}>Cancel</button>
 <button className="alt" onClick={()=>run('reject')}>Confirm rejection</button></div>)}</>)}
 {file.Phase==='Settled'&&<button className="alt" onClick={()=>window.print()}>Print report</button>}
 <h2>Document history</h2>
 <ol>{file.History.map(r=><li key={r.Version}><b>{r.Version} · {r.Phase}</b><span>{r.Actor} / {r.Op}</span></li>)}</ol>
 </>}</section></div></fieldset><p>Training simulation only. No bank payment or legal title transfer.</p></main>
}
createRoot(document.querySelector('#root')).render(<App/>)
