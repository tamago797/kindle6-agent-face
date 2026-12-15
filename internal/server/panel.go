package server

import "net/http"

// handlePanel serves a tiny self-contained control page so a phone or
// computer browser on the same Wi-Fi can drive the face without curl.
// The token is kept in the browser's localStorage, never in the page.
func (s *Server) handlePanel(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(panelHTML))
}

const panelHTML = `<!doctype html>
<html lang="zh-Hant"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Kindle Agent Face</title>
<style>
body{font-family:system-ui,sans-serif;margin:0;padding:16px;background:#111;color:#eee}
h1{font-size:20px} .row{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0}
button{flex:1 1 30%;padding:14px 8px;font-size:16px;border-radius:10px;border:1px solid #555;background:#222;color:#eee}
button:active{background:#444} input{width:100%;padding:12px;font-size:16px;border-radius:10px;border:1px solid #555;background:#222;color:#eee;box-sizing:border-box}
img{width:100%;max-width:420px;display:block;margin:12px auto;background:#fff;border-radius:8px}
label{font-size:13px;color:#aaa} #msg{color:#9f9;min-height:1.2em}
</style></head><body>
<h1>Kindle Agent Face 控制台</h1>
<label>Token（第一次輸入後會記在這台瀏覽器）</label>
<input id="token" type="password" autocomplete="off">
<label>訊息（英文/數字；中文請用 POST /image）</label>
<input id="message" placeholder="hello from wifi">
<div class="row">
<button onclick="face('muse','thinking')">Muse 思考中</button>
<button onclick="face('muse','working')">Muse 執行中</button>
<button onclick="face('muse','done')">Muse 完成</button>
</div>
<div class="row">
<button onclick="face('claude-code','thinking')">Claude Code 思考中</button>
<button onclick="face('claude-code','working')">Claude Code 執行中</button>
<button onclick="face('claude-code','done')">Claude Code 完成</button>
</div>
<div class="row">
<button onclick="face(currentAgent,'waiting')">等待輸入</button>
<button onclick="face(currentAgent,'error')">錯誤</button>
<button onclick="face(currentAgent,'idle')">待機</button>
<button onclick="face(currentAgent,'sleep')">睡覺</button>
</div>
<p id="msg"></p>
<img id="preview" alt="目前表情預覽">
<script>
let currentAgent='muse';
const tokenEl=document.getElementById('token');
tokenEl.value=localStorage.getItem('agentface-token')||'';
tokenEl.onchange=()=>{localStorage.setItem('agentface-token',tokenEl.value);preview();};
function headers(){return {'Content-Type':'application/json','Authorization':'Bearer '+tokenEl.value};}
async function face(agent,state){
  currentAgent=agent;
  const message=document.getElementById('message').value;
  try{
    const r=await fetch('/face',{method:'POST',headers:headers(),body:JSON.stringify({agent,state,message})});
    const j=await r.json();
    document.getElementById('msg').textContent=r.ok?('已顯示：'+j.agent+' / '+j.state):('失敗：'+(j.error||r.status));
  }catch(e){document.getElementById('msg').textContent='連不上 Kindle：'+e;}
  preview();
}
async function preview(){
  try{
    const r=await fetch('/preview.png',{headers:headers()});
    if(r.ok){document.getElementById('preview').src=URL.createObjectURL(await r.blob());}
  }catch(e){}
}
preview();
</script></body></html>`
