// Minimal local preview shim for .dc.html (not the real runtime): static render of renderVals().
class DCLogic{constructor(p){this.props=p||{};this.state={}}setState(o){Object.assign(this.state,o);window.__rerender&&window.__rerender()}}
window.DCLogic=DCLogic;
document.addEventListener('DOMContentLoaded',()=>{
  const x=document.querySelector('x-dc'); const tpl=x.innerHTML; const src=document.querySelector('script[type="text/x-dc"]').textContent;
  const C=new Function('DCLogic',src+';return Component;')(DCLogic); const inst=new C({});
  const get=(p,sc)=>{p=p.trim(); if(p==='true')return true; if(p==='false')return false; return p.split('.').reduce((o,k)=>o==null?undefined:o[k],sc)};
  const interp=(s,sc)=>{const m=s.match(/^\s*\{\{([^}]+)\}\}\s*$/); if(m)return get(m[1],sc); return s.replace(/\{\{([^}]+)\}\}/g,(_,p)=>{const v=get(p,sc);return v==null?'':v})};
  function walk(node,sc,out){
    if(node.nodeType===3){out.appendChild(document.createTextNode(interp(node.textContent,sc)));return}
    if(node.nodeType!==1)return;
    const tag=node.tagName.toLowerCase();
    if(tag==='helmet'){[...node.childNodes].forEach(c=>document.head.appendChild(c.cloneNode(true)));return}
    if(tag==='sc-for'){const list=interp(node.getAttribute('list'),sc)||[];const as=node.getAttribute('as');list.forEach((it,i)=>{const s2=Object.assign({},sc,{[as]:it,$index:i});[...node.childNodes].forEach(c=>walk(c,s2,out))});return}
    if(tag==='sc-if'){if(interp(node.getAttribute('value'),sc))[...node.childNodes].forEach(c=>walk(c,sc,out));return}
    const el=document.createElement(tag);
    for(const a of node.attributes){const v=interp(a.value,sc); if(/^on[A-Z]/.test(a.name)){if(typeof v==='function')el.addEventListener(a.name.slice(2).toLowerCase(),v)} else if(v!==false&&v!=null)el.setAttribute(a.name,v)}
    [...node.childNodes].forEach(c=>walk(c,sc,el)); out.appendChild(el);
  }
  const host=document.createElement('div'); x.replaceWith(host);
  const t=document.createElement('template'); t.innerHTML=tpl;
  window.__rerender=()=>{host.innerHTML='';const v=inst.renderVals();[...t.content.childNodes].forEach(c=>walk(c,v,host))};
  window.__rerender(); inst.componentDidMount&&inst.componentDidMount();
});
