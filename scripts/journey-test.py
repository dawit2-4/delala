#!/usr/bin/env python3
"""Delala end-to-end journey checks against a running backend + database.

Usage:
  ADMIN_PHONE=+2519XXXXXXXX ADMIN_PASSWORD=... python3 scripts/journey-test.py
  API_BASE_URL=http://localhost:8080/api/v1 (default)

Creates throwaway broker/buyer accounts and a property on each run; use a
development database only. Covers journeys A-E: auth, marketplace publish,
buyer favorites/inquiry, broker analytics/inquiries, admin users/feature/
insights/audit, game, refresh rotation/reuse, password-reset rejection.
"""
import os
import json, urllib.request, urllib.error, uuid, mimetypes, io
B=os.environ.get('API_BASE_URL','http://localhost:8080/api/v1').rstrip('/')
def req(method,path,token=None,body=None,raw=None,ctype=None):
    data=raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    r=urllib.request.Request(B+path,data=data,method=method)
    if token: r.add_header('Authorization','Bearer '+token)
    if data is not None: r.add_header('Content-Type',ctype or 'application/json')
    try:
        with urllib.request.urlopen(r) as resp: return resp.status, json.loads(resp.read() or b'{}')
    except urllib.error.HTTPError as e:
        b=e.read()
        try: return e.code, json.loads(b or b'{}')
        except: return e.code, {'raw':b.decode(errors='replace')}
suf=str(uuid.uuid4().int)[:8]
def phone(n): return f"+2519{n}{suf[:7]}"
checks=[]
def check(name,cond,extra=''):
    checks.append(cond); print(('PASS' if cond else 'FAIL'),name,extra)
# register broker + buyer
st,broker=req('POST','/auth/register',body={'fullName':'Journey Broker','phoneNumber':phone(1),'email':f'jb{suf}@example.com','password':'BrokerPass123','role':'DELALA'})
check('register broker DELALA',st==201 and broker['user']['role']=='DELALA',str(st))
bt=broker['accessToken']; broker_id=broker['user']['id']
st,buyer=req('POST','/auth/register',body={'fullName':'Journey Buyer','phoneNumber':phone(2),'email':f'jbuy{suf}@example.com','password':'BuyerPass123'})
check('register buyer CUSTOMER',st==201 and buyer['user']['role']=='CUSTOMER')
ut=buyer['accessToken']
# customer cannot create property
prop={'title':f'Journey Villa {suf}','description':'A spacious journey test villa near Bole with garden and parking.','propertyType':'VILLA','priceEtb':12500000,'currency':'ETB','location':'Bole','neighborhood':'Bole','city':'Addis Ababa','areaSqm':240,'bedrooms':4,'bathrooms':3,'parkingSpaces':2,'features':['Garden','Parking']}
st,_=req('POST','/properties',ut,prop); check('customer create property 403',st==403,str(st))
# broker creates draft (default INACTIVE)
st,p=req('POST','/properties',bt,prop); check('broker create draft',st==201 and p['status']=='INACTIVE' and p['priceEtb']==12500000,f"{st} {p.get('status')} {p.get('priceEtb')}")
pid=p['id']
st,lst=req('GET','/properties?q=Journey%20Villa%20'+suf+''); check('draft hidden publicly',st==200 and lst['total']==0,str(lst.get('total')))
st,_=req('GET',f'/properties/{pid}'); check('draft detail 404 public',st==404,str(st))
st,p=req('PUT',f'/properties/{pid}/status',bt,{'status':'AVAILABLE'}); check('publish via status endpoint',st==200 and p['status']=='AVAILABLE')
st,lst=req('GET','/properties?q=Journey%20Villa%20'+suf+'&minPrice=12000000&maxPrice=13000000'); check('search+whole-ETB price filter',st==200 and lst['total']==1)
st,lst=req('GET','/properties?minPrice=13000001'); check('price filter excludes',all(x['id']!=pid for x in lst['items']))
# multipart upload tiny PNG
png=bytes.fromhex('89504e470d0a1a0a0000000d49484452000000010000000108060000001f15c4890000000a49444154789c63000100000500010d0a2db40000000049454e44ae426082')
boundary='----journeyboundary'
raw=(f'--{boundary}\r\nContent-Disposition: form-data; name="propertyId"\r\n\r\n{pid}\r\n'
     f'--{boundary}\r\nContent-Disposition: form-data; name="displayOrder"\r\n\r\n0\r\n'
     f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="villa.png"\r\nContent-Type: image/png\r\n\r\n').encode()+png+f'\r\n--{boundary}--\r\n'.encode()
st,m=req('POST','/properties/media/upload',bt,raw=raw,ctype=f'multipart/form-data; boundary={boundary}')
check('multipart upload',st in (200,201),f"{st} {m}")
url=m.get('mediaUrl') or m.get('url') or ''
if url.startswith('/'): url=B.removesuffix('/api/v1')+url
try:
    with urllib.request.urlopen(url) as r: check('uploaded image served',r.status==200 and len(r.read())>0,url)
except Exception as e: check('uploaded image served',False,str(e))
st,p=req('GET',f'/properties/{pid}'); check('detail has media+features',len(p['media'])==1 and 'Garden' in p['features'])
# views, favorite, inquiry, contact
st,_=req('POST',f'/properties/{pid}/views',ut,{}); check('record view',st==200,str(st))
st,_=req('POST','/favorites',ut,{'propertyId':pid}); check('favorite add',st==201)
st,f=req('GET','/favorites',ut); check('favorites list real property',any(x['id']==pid for x in f['items']))
st,inq=req('POST','/inquiries',ut,{'propertyId':pid,'message':'Hello, I would like to arrange a viewing this week.'})
check('inquiry submit',st==201 and inq['status']=='NEW')
st,bl=req('GET','/inquiries/broker',bt); check('broker inquiries all',any(x['id']==inq['id'] for x in bl['items']))
st,_=req('PUT',f"/inquiries/{inq['id']}/status",bt,{'status':'CONTACTED'}); check('inquiry status update',st==200)
st,my=req('GET','/inquiries/my',ut); check('buyer sees CONTACTED',any(x['id']==inq['id'] and x['status']=='CONTACTED' for x in my['items']))
st,c=req('GET',f'/contacts/delalas/{broker_id}',ut); check('contact reveal',st==200 and c.get('phone'),f"{st} {c}")
st,_=req('GET',f'/contacts/delalas/{broker_id}'); check('contact reveal unauth 401',st==401,str(st))
# analytics broker + admin
st,a=req('GET','/analytics/me',bt); check('broker analytics',st==200 and a['totalProperties']>=1 and a['totalInquiries']>=1,str(a)[:160])
st,admin=req('POST','/auth/login',body={'phoneNumber':os.environ.get('ADMIN_PHONE','+251911111111'),'password':os.environ.get('ADMIN_PASSWORD','AdminPass12345')})
at=admin['accessToken']; check('admin login SUPER_ADMIN',admin['user']['role']=='SUPER_ADMIN')
st,u=req('GET','/admin/users',at); check('admin users list',st==200 and len(u['items'])>=3)
st,_=req('GET','/admin/users',ut); check('admin users forbidden for buyer',st==403,str(st))
st,_=req('PUT',f'/admin/properties/{pid}/feature',at,{}); check('admin feature',st==200)
st,f=req('GET','/properties/featured'); check('featured contains property',any(x['id']==pid for x in f['items']))
st,obs=req('POST','/market-insights',at,{'neighborhood':'Bole','observationDate':'2026-12-14','sourceDescription':'Journey observation: demand steady.'})
check('admin create insight',st==201,str(st))
st,_=req('POST','/market-insights',bt,{'neighborhood':'Bole','observationDate':'2026-12-14','sourceDescription':'broker attempt'})
check('broker create insight 403',st==403,str(st))
st,logs=req('GET','/admin/audit-logs',at); check('audit logs non-empty',st==200 and len(logs['items'])>0)
# game no leak
st,g=req('GET','/game/round',ut); check('game round no price leak',st==200 and g['property']['priceEtb']==0,str(g['property'].get('priceEtb')))
st,guess=req('POST','/game/guess',ut,{'roundId':g['roundId'],'propertyId':g['property']['id'],'guessedEtb':10000000})
check('game guess whole ETB',st==201 and guess['actualEtb']>100000,str(guess)[:160])
st,lb=req('GET','/game/leaderboard',ut); check('leaderboard',st==200 and len(lb['items'])>0)
# refresh rotation + reuse revocation
rt=buyer['refreshToken']
st,r1=req('POST','/auth/refresh',body={'refreshToken':rt}); check('refresh rotates',st==200 and r1['refreshToken']!=rt)
st,_=req('POST','/auth/refresh',body={'refreshToken':rt}); check('refresh reuse rejected',st==401,str(st))
# forgot password generic + wrong code
st,_=req('POST','/auth/forgot-password',body={'phoneNumber':phone(2)}); check('forgot generic 200',st==200)
st,_=req('POST','/auth/reset-password',body={'phoneNumber':phone(2),'code':'000000','newPassword':'NewBuyerPass123'})
check('wrong reset code rejected',st in (400,401),str(st))
print(f"\n{sum(1 for c in checks if c)}/{len(checks)} journey checks passed")
raise SystemExit(0 if all(checks) else 1)
