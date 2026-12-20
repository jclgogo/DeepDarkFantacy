const $ = id => document.getElementById(id)
const panel = $('screen'), media = $('media')
const pick = items => items[Math.floor(Math.random()*items.length)]
const cards = library.flatMap(person=>person.photos.map(src=>({person,src})))
const historyStack=[]
let current=null, pending=null, timer, paused=false, generation=0

function schedule(){
  clearTimeout(timer)
  if(!paused && media.hidden && !pending) timer=setTimeout(()=>move(1),8000)
}

function stop(){
  generation++
  pending=null
  media.pause()
  media.hidden=$('exit').hidden=true
  media.removeAttribute('src')
  media.load()
  panel.disabled=!current
  $('status').textContent='PHOTO  /  08 SEC'
  schedule()
}

async function move(direction){
  if(!media.hidden) stop()
  clearTimeout(timer)
  const previous=direction<0 && historyStack.length>0
  // 每次向前独立抽图。历史只用于回退，不限制下一次抽取。
  const card=previous ? historyStack.at(-1) : pick(cards.filter(c=>c!==current))
  const image=new Image()
  pending=image
  $('status').textContent='照片加载中…'
  image.src=card.src
  try{
    await image.decode()
  }catch{
    if(pending!==image) return
    pending=null
    $('status').textContent='照片加载失败，请切换重试'
    checkSession()
    schedule()
    return
  }
  // 新请求或点击旧照片播放后，迟到的图片不能再覆盖屏幕。
  if(pending!==image) return
  pending=null
  if(previous) historyStack.pop()
  else if(current){
    historyStack.push(current)
    if(historyStack.length>100) historyStack.shift()
  }

  const {person}=card
  image.alt=person.name
  panel.querySelector('img').replaceWith(image)
  current=card
  panel.disabled=false
  $('name').textContent=person.alias
  const label=document.createElement('small')
  label.textContent=person.name.toUpperCase()
  $('name').append(label)
  $('counter').textContent=String(cards.indexOf(card)+1).padStart(2,'0')+' / '+cards.length
  $('status').textContent='PHOTO  /  08 SEC'
  schedule()
}

panel.onclick=()=>{
  if(!current || !media.hidden) return
  pending=null
  const [title,src]=pick(current.person.clips)
  clearTimeout(timer)
  const id=++generation
  panel.disabled=true
  $('status').textContent='▶ '+title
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
  media.addEventListener('error',checkSession)
  addEventListener('pageshow',e=>{if(e.persisted)checkSession()})
}

async function checkSession(){
  if(location.protocol==='file:') return
  try{
    const res=await fetch('/van/library.js',{method:'HEAD',cache:'no-store'})
    if(res.status===401)location.replace('/van/login')
  }catch{}
}
