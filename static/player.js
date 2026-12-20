const $ = id => document.getElementById(id)
const panel = $('screen'), media = $('media'), photo = panel.querySelector('img')
const pick = items => items[Math.floor(Math.random()*items.length)]
const cards = library.flatMap(person=>person.photos.map(src=>({person,src})))
let bag=[], historyStack=[], position=-1, timer, paused=false, generation=0
function schedule(){
  clearTimeout(timer)
  if(!paused && media.hidden) timer=setTimeout(()=>move(1),8000)
}
function stop(){
  generation++
  media.pause()
  media.hidden=$('exit').hidden=true
  media.removeAttribute('src')
  media.load()
  panel.disabled=false
  $('status').textContent='PHOTO  /  08 SEC'
  schedule()
}
function move(direction){
  stop()
  if(position+direction<0) return
  const last=historyStack[position]
  position+=direction
  if(!historyStack[position]){
    if(!bag.length) bag=cards.slice()
    const options=bag.filter(c=>c.person!==last?.person)
    // Keep enough other portraits to separate repeated appearances.
    const valid=options.filter(c=>library.every(person=>
      bag.filter(x=>x.person===person && x!==c).length<=Math.ceil((bag.length-1)/2)))
    const card=pick(valid.length?valid:options.length?options:bag)
    bag.splice(bag.indexOf(card),1)
    historyStack.push(card)
    if(historyStack.length>100){historyStack.shift();position--}
  }
  $('prev').disabled=!position
  const {person,src}=historyStack[position]
  photo.src=src
  photo.alt=person.name
  $('name').textContent=person.alias
  const label=document.createElement('small')
  label.textContent=person.name.toUpperCase()
  $('name').append(label)
  $('counter').textContent=String(cards.indexOf(historyStack[position])+1).padStart(2,'0')+' / '+cards.length
}
panel.onclick=()=>{
  const {person}=historyStack[position]
  const [title,src]=pick(person.clips)
  clearTimeout(timer)
  const id=++generation
  panel.disabled=true
  $('status').textContent='▶ '+title
  media.className=src.endsWith('.mp3')?'audio':''
  media.hidden=$('exit').hidden=false
  media.src=src
  media.muted=false
  media.volume=1
  media.play().catch(()=>{
    if(id!==generation)return
    stop()
    $('status').textContent='播放失败，请重试或切换照片'
  })
}
media.onended=stop
$('exit').onclick=stop
$('next').onclick=()=>move(1)
$('prev').onclick=()=>move(-1)
$('pause').onclick=()=>{
  paused=!paused
  $('pause').textContent=paused?'▶ 继续轮播':'Ⅱ 暂停轮播'
  schedule()
}
document.addEventListener('keydown',e=>{
  if(e.key==='Escape')stop()
  if(e.target===media)return
  if(e.key==='ArrowLeft')move(-1)
  if(e.key==='ArrowRight')move(1)
})
move(1)

// 本地文件预览不经过认证服务。
if(location.protocol!=='file:'){
  const logout=$('logout')
  logout.hidden=false
  logout.onclick=async()=>{
    stop()
    logout.disabled=true
    try{
      const res=await fetch('/van/api/logout',{method:'POST'})
      if(res.status===204){location.replace('/van/login');return}
    }catch{}
    logout.disabled=false
    $('status').textContent='退出失败，请重试'
  }
  async function checkSession(){
    try{
      const res=await fetch('/van/library.js',{method:'HEAD',cache:'no-store'})
      if(res.status===401)location.replace('/van/login')
    }catch{}
  }
  photo.addEventListener('error',checkSession)
  media.addEventListener('error',checkSession)
  addEventListener('pageshow',e=>{if(e.persisted)checkSession()})
}
