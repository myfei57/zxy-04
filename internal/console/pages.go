package console

import (
	"fmt"
	"net/http"
)

const pageShell = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>%s</title>
<style>
body{font-family:system-ui,sans-serif;margin:2rem;background:#f4f6f8;color:#1f2937}
h1{font-size:1.25rem} table{border-collapse:collapse;background:#fff;width:100%%}
th,td{border:1px solid #dde3ea;padding:.4rem .6rem;text-align:left;font-size:.9rem}
th{background:#e8edf3} .badge{display:inline-block;padding:.1rem .5rem;border-radius:999px;font-size:.75rem}
.ok{background:#d9f6dd;color:#0a7a2f}.bad{background:#fde2e2;color:#b00020}.mid{background:#e8ecf1;color:#555}
</style></head><body>
<nav><a href="/">总览</a> · <a href="/console/devices">设备</a> · <a href="/console/configs">配置</a> · <a href="/console/rollouts">批次</a> · <a href="/console/audit">审计</a></nav>
<h1>%s</h1><div id="app">加载中…</div>
<script>%s</script></body></html>`

const commonJS = `
async function getJSON(u){const r=await fetch(u);return r.json()}
function esc(v){return String(v).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]))}
function table(rows,cols){return '<table><tr>'+cols.map(c=>'<th>'+c+'</th>').join('')+'</tr>'+rows.map(r=>'<tr>'+r.map(c=>'<td>'+c+'</td>').join('')+'</tr>').join('')+'</table>'}
function badge(s){const m={'active':'ok','acked':'ok','completed':'ok','healthy':'ok','running':'ok','suspended':'mid','paused':'mid','delivered':'mid','published':'ok','failed':'bad','retired':'bad','rolled_back':'bad','offline':'bad','degraded':'mid','draft':'mid'};return '<span class="badge '+(m[s]||'mid')+'">'+esc(s)+'</span>'}
`

func (a *API) index(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
Promise.all([getJSON('/api/overview'),getJSON('/api/metrics')]).then(([o,m])=>{
  const dev=o.devices, rl=o.rollouts, dl=o.deliveries;
  document.getElementById('app').innerHTML='<p>设备 '+m.devices+'（活跃 '+m.activeDevices+'，暂停 '+m.suspended+'）；配置版本 '+m.versions+'，当前生效 '+o.effective+'。</p>'+
    '<p>批次：运行 '+rl.running+'、暂停 '+rl.paused+'、完成 '+rl.completed+'、回滚 '+rl.rolled_back+'；下发：待处理 '+dl.pending+'、已下发 '+dl.delivered+'、已确认 '+dl.acked+'、失败 '+dl.failed+'。</p>'+
    '<p>确认设备 '+o.confirmed+'；健康：'+Object.keys(o.health).map(k=>k+'='+o.health[k]).join('，')+'；审计事件：'+Object.keys(o.auditEvents).map(k=>k+'='+o.auditEvents[k]).join('，')+'</p>';
})`
	servePage(w, "DeviceDeploy 总览", "DeviceDeploy 总览", script)
}

func (a *API) devicesPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/devices').then(items=>{
  const counts={}; items.forEach(x=>{counts[x.status]=(counts[x.status]||0)+1});
  document.getElementById('app').innerHTML='<p>按状态：'+Object.keys(counts).map(k=>k+'='+counts[k]).join('，')+'；支持 ?status= & ?prefix= & ?receivable=1 过滤。</p>'+
    table(items.map(x=>[esc(x.id.slice(0,8)),esc(x.name),esc(x.group_id.slice(0,8)),esc(x.region_id.slice(0,8)),badge(x.status),x.confirmed_version,esc(x.created_at)]),['设备','名称','分组','区域','状态','已确认版本','注册时间']);
})`
	servePage(w, "设备", "设备列表", script)
}

func (a *API) configsPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/configs').then(c=>{
  const s=c.stats;
  document.getElementById('app').innerHTML='<p>共 '+s.total+' 个版本：已发布 '+s.published+'、草稿 '+s.draft+'、当前生效 '+c.effective+'。</p>'+
    table(c.versions.map(x=>[x.version,esc(x.name),badge(x.status),x.effective?'是':'否',esc(x.content.slice(0,40)),esc(x.published_at||'')]),['版本','名称','状态','生效','内容','发布时间']);
})`
	servePage(w, "配置", "配置版本", script)
}

func (a *API) rolloutsPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/rollouts').then(r=>{
  document.getElementById('app').innerHTML='<p>批次状态：'+Object.keys(r.stats).map(k=>k+'='+r.stats[k]).join('，')+'；暂停 '+r.paused+'，回滚 '+r.rolledBack+'。</p>'+
    table(r.batches.map(x=>[esc(x.id.slice(0,8)),x.version,esc(x.group_id.slice(0,8)),esc(x.region_id.slice(0,8)),badge(x.status),esc(x.started_at||''),esc(x.rollback_reason||'')]),['批次','配置版本','分组','区域','状态','开始时间','回滚原因']);
})`
	servePage(w, "批次", "灰度批次", script)
}

func (a *API) auditPage(w http.ResponseWriter, _ *http.Request) {
	script := commonJS + `
getJSON('/api/audit').then(a=>{
  document.getElementById('app').innerHTML='<p>审计事件：'+Object.keys(a.summary).map(k=>k+'='+a.summary[k]).join('，')+'；共 '+a.count+' 条。</p>'+
    table(a.entries.slice(-20).reverse().map(x=>[esc(x.event),esc(x.detail),esc(x.at)]),['事件','详情','时间']);
})`
	servePage(w, "审计", "操作审计", script)
}

func servePage(w http.ResponseWriter, title, heading, script string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(fmt.Sprintf(pageShell, title, heading, script)))
}
