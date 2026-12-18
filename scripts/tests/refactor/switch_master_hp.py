"""Switch the original lab Master and optional pages; never restore its live database."""
import hashlib,json,pathlib,re,subprocess,sys,time,urllib.request

config=pathlib.Path(sys.argv[1]).resolve()
match=re.fullmatch(r'/opt/happyrelay/review-tests/(HP[0-9]{2})/[0-9TZ-]+-[0-9a-f]{6}/master-config.json',str(config));assert match
c=json.loads(config.read_text());assert c['task']==match.group(1)
run=config.parent.name
backup=pathlib.Path('/opt/happyrelay/review-backups')/c['task']/run/'master'
candidate=config.parent/'master.next'
default_pages=('index.html','terminal.html','tz.html','tz2.html','assets/tz2-Bq8IiKgL.js')
pages=tuple(c.get('public_files', default_pages))
assert pages in (default_pages,('index.html','assets/index-DkqF5UhK.js'))
def sha(p):return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def call(*args):return subprocess.check_output(args,text=True,timeout=50).strip()
mode=sys.argv[2];assert mode in ('candidate','restore')
source=candidate if mode=='candidate' else backup
wanted=c['candidate_sha256'] if mode=='candidate' else c['before_sha256']
assert sha(source)==wanted
assert sha(backup)==c['before_sha256']
assets=config.parent/'public.tar'
if c.get('public_sha256'):
    assert sha(assets)==c['public_sha256']
    assert all((backup.parent/page).is_file() for page in pages)
if call('systemctl','is-active','happyrelay-master.service')=='active':
    pid=int(call('systemctl','show','happyrelay-master.service','-p','MainPID','--value'))
    assert sha('/proc/%d/exe'%pid) in (c['candidate_sha256'],c['before_sha256'])
call('systemctl','stop','happyrelay-master.service')
call('install','-m','0755',str(source),'/opt/happyrelay/master/bin/master')
if c.get('public_sha256'):
    if mode=='candidate':
        with assets.open('rb') as stream:
            subprocess.run(['tar','-xf','-','-C','/opt/happyrelay/master/public'],stdin=stream,timeout=50,check=True)
    else:
        for page in pages:
            call('cp','-a',str(backup.parent/page),'/opt/happyrelay/master/public/'+page)
call('systemctl','start','happyrelay-master.service')
for i in range(60):
    try:
        with urllib.request.urlopen('http://127.0.0.1:18888/api/v1/system/info',timeout=2) as r:assert r.status==200
        break
    except Exception:
        if i==59:raise
        time.sleep(.5)
pid=int(call('systemctl','show','happyrelay-master.service','-p','MainPID','--value'))
assert sha('/proc/%d/exe'%pid)==wanted
print(json.dumps({'mode':mode,'pid':pid,'sha256':wanted,'database_restored':False}))
