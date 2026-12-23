//@post {"bloom":0.17,"expo":1.15,"sat":1.10}
#define FAR 60.
#define RELAX .62
#define STEPS 260
#define AIR 1
#include light
#include def
#ifndef FROM
#define FROM vec3(-.35,-.72,7.6)
#define TO vec3(.02,.98,0.)
#define ZOOM 1.42
#endif
// a beast as long as a coastline, rising out of the storms of a gas giant
const vec3 SUNDIR=normalize(vec3(-.115,.140,-.983));
const vec3 A=vec3(.42,1.42,.80),B=vec3(2.85,3.05,-1.75),C=vec3(3.05,-3.4,-2.1); // the bend of its neck
const vec3 HF=normalize(A-B),HS=normalize(cross(B-A,C-B)),HU=cross(HS,HF);       // its head: forward, side, up
const vec2 HINGE=vec2(.02,-.20);const float OPEN=.56;
float id,gs,gth,gr,fx,fb,skin;
vec3 toHead(vec3 p){p-=A;return vec3(dot(p,HF),dot(p,HU),dot(p,HS));}
vec2 bez(vec3 p){ // distance to the bend, and how far along it
  vec3 a=B-A,b=A-2.*B+C,c=a*2.,d=A-p;float kk=1./dot(b,b),kx=kk*dot(a,b),ky=kk*(2.*dot(a,a)+dot(d,b))/3.,kz=kk*dot(d,a);
  float q1=ky-kx*kx,p3=q1*q1*q1,q=kx*(2.*kx*kx-3.*ky)+kz,h=q*q+4.*p3;
  if(h>=0.){h=sqrt(h);vec2 x=(vec2(h,-h)-q)/2.;vec2 w=sign(x)*pow(abs(x),vec2(1./3.));float t=clamp(w.x+w.y-kx,0.,1.);return vec2(length(d+(c+b*t)*t),t);}
  float z=sqrt(-q1),v=acos(clamp(q/(q1*z*2.),-1.,1.))/3.,m=cos(v),n=sin(v)*1.7320508;vec2 t=clamp(vec2(m+m,-n-m)*z-kx,0.,1.);
  float d1=length(d+(c+b*t.x)*t.x),d2=length(d+(c+b*t.y)*t.y);return d1<d2?vec2(d1,t.x):vec2(d2,t.y);
}
float scale(vec2 q){q.x+=.5*mod(floor(q.y),2.);vec2 f=fract(q)-vec2(.5,.35);return sat(1.-dot(f,f)*2.4);}
// the hide of its body: belly towards u, back away from it
float hide(float u,float v,float s,float r){
  float th=atan(v,u),a=abs(th);gs=s;gth=th;gr=r;
  float d=length(vec2(u,v))-r,bel=smoothstep(1.05,.80,a),bk=smoothstep(1.75,2.25,a);
  float b=fract(s*2.7);d-=bel*.055*b*r;                                                       // broad bands across the belly
  d-=(1.-bel)*(1.-bk)*.040*r*scale(vec2(s*3.4,a*r*5.2));                                       // scales on its sides
  float pl=fract(s*1.7);d-=bk*.13*r*(1.-pl)*(1.-pl);                                           // plates along the back
  return d>.2?d-.01:d-.030*r*fbm(vec3(s*1.7,th*1.8,1.),3);
}
// a sail on its back, stretched between spines
float sail(float up,float v,float s,float r,float H){
  s-=.42*(up-r);float c=(floor(s*1.7)+.5)/1.7,ds=s-c,k=sat(abs(ds)*3.4);
  float top=H*(1.-.42*k*(2.-k));float mem=max(abs(v)-.010-.02*sat(1.-up/H),up-r-top);
  float rib=length(vec2(ds,v))-mix(.055,.012,sat((up-r)/H));rib=max(rib,up-r-H*1.22);
  float d=min(mem,rib);fb=rib;fx=sat((up-r)/H);return max(d,r*.6-up)*.62;
}
float hw(float x){float t=sat((x-.1)/1.75);return mix(.50,.205,pow(t,.8))+.045*exp(-pow((x-1.62)/.2,2.));}
float hh(float x){float t=sat((x-.1)/1.75);return mix(.36,.125,t)+.045*exp(-pow((x-1.58)/.2,2.));}
float cyy(float x){return mix(.15,.02,sat((x-.1)/1.75));}
float jw(float x){return mix(.45,.150,sat(x/1.62));}
float jy(float x){float t=sat(x/1.62);return -.05+.09*t*t;}
float frill(vec3 q){ // the fan behind its head
  float ro=length(q.yz),ph=atan(q.y,q.z);const float N=.262;
  float k=clamp(round((ph+.62)/N),0.,8.)*N-.62,dp=ph-k;
  float R=2.05*(.62+.42*sin(sat((ph+.95)/2.55)*PI*.86+.25));
  float sc=sat(abs(dp)/(N*.5));float edge=R*(1.-.20*sc*(2.-sc));
  float o=ro-.40;float x=q.x+.34+.50*o+.05*o*o-.055*ro*cos(dp/N*TAU)*.5;
  float e=max(abs(x)*.80-.010,max(ro-edge,-ph-.80));
  float rib=length(vec2(dp*ro,x*.85))-mix(.055,.012,sat(ro/R));rib=max(rib,ro-R*1.13);
  fb=rib;fx=sat(ro/R);return min(e,rib)*.62;
}
float headd(vec3 q){ // q.z is mirrored
  float x=q.x,z=q.z;
  vec2 c=abs(vec2(q.y-cyy(x),z))-vec2(hh(x),hw(x))+.12;
  float d=length(max(c,0.))+min(max(c.x,c.y),0.)-.12;d=smax(d,x-1.80,.18);d=smax(d,-x-.45,.3);
  d=smin(d,sdEll(q-vec3(-.15,.13,0),vec3(.72,.50,.56)),.2);
  d=smin(d,sdTaper(q,vec3(-.15,.50,.37),vec3(1.02,.245,.27),.125,.050),.07);                   // the brow
  d=smin(d,sdTaper(q,vec3(-.35,-.12,.44),vec3(.42,-.12,.415),.20,.085),.10);                    // cheek
  d=smin(d,sdTaper(q,vec3(1.66,.05,0.),vec3(1.93,-.40,0.),.13,.010),.10);                       // hook of the snout
  d=smin(d,sdTaper(q,vec3(1.40,.17,.12),vec3(1.66,.20,.13),.055,.045),.06);                     // nostrils
  float pal=sdEll(q-vec3(.72,-.26,0),vec3(1.06,.235,.31));
  d=smax(d,-pal,.035);
  if(d>.12)return d-.01;
  return d-.020*fbm(q*4.5,4)-.012*smoothstep(.1,.5,q.y)*scale(vec2(x*6.,z*9.));
}
float jaw(vec3 j){
  float x=j.x;vec2 c=abs(vec2(j.y-jy(x),j.z))-vec2(mix(.155,.075,sat(x/1.6)),jw(x))+.065;
  float d=length(max(c,0.))+min(max(c.x,c.y),0.)-.065;d=smax(d,x-1.64,.14);d=smax(d,-x-.22,.2);
  d=smax(d,-sdEll(j-vec3(.72,.13,0),vec3(.98,.17,.28)),.03);
  d=smin(d,sdTaper(j,vec3(1.42,-.08,.05),vec3(1.50,-.42,.07),.075,.008),.06);                   // barbs of the chin
  d=smin(d,sdTaper(j,vec3(1.05,-.12,.16),vec3(1.00,-.40,.22),.065,.008),.06);
  d=smin(d,sdTaper(j,vec3(.62,-.14,.26),vec3(.50,-.42,.36),.070,.008),.06);
  return d>.12?d-.006:d-.016*fbm(j*5.+3.,4);
}
float teeth(vec3 q,vec3 j){
  float i=clamp(round((q.x-.50)/.135),0.,9.),x=.50+.135*i,L=(.15+.13*h11(i+2.))*(i==8.||i==6.?1.65:1.);
  vec3 b=vec3(x,cyy(x)-hh(x)+.03,hw(x)*.86);float d=sdTaper(q,b,b+vec3(.03,-L-.03,-.035),.042,.003);
  i=clamp(round((j.x-.47)/.135),0.,8.);x=.47+.135*i;L=(.13+.12*h11(i+20.))*(i==8.?1.9:1.);
  b=vec3(x,jy(x)+.05,jw(x)*.84);return min(d,sdTaper(j,b,b+vec3(.03,L+.03,-.03),.040,.003));
}
float horn(vec3 q,vec3 a,vec3 b,vec3 c,vec3 e,float r){
  float d=sdTaper(q,a,b,r,r*.78);d=smin(d,sdTaper(q,b,c,r*.78,r*.42),.03);d=smin(d,sdTaper(q,c,e,r*.42,.004),.03);
  return d-.010*sin(length(q-a)*62.)*sat(r*6.)*smoothstep(1.9,.2,length(q-a));
}
const vec3 K1=vec3(-3.75,-2.55,-4.3),K2=vec3(-.2,-4.1,-13.);
vec3 wb; vec2 wf; float bid; // what belongs to the nearest part
void skinOf(float e,inout float d){if(e<d){d=e;bid=1.;wb=vec3(gs,gth,gr);}}
void sheet(float e,inout float d){if(e<d){d=e;bid=2.;wf=vec2(fb,fx);}}
void bony(float e,float i,inout float d){if(e<d){d=e;bid=i;}}
float map(vec3 p){
  float d=1e5,e;bid=1.;
  // the head and what is fixed to it
  vec3 h=toHead(p);float far=length(h-vec3(-.2,.2,0))-2.75;
  if(far<.5){
    vec3 q=vec3(h.xy,abs(h.z)),j=vec3(rot(OPEN)*(q.xy-HINGE),q.z);
    float m=length(q-vec3(.55,-.12,.1))-1.75;
    if(m<.4){
      d=headd(q);bid=6.;
      e=jaw(j);if(e<d)bid=7.;d=smin(d,e,.05);
      if(q.x>.2)bony(teeth(q,j),4.,d);
      float sx=clamp(round((q.x-.15)/.23),0.,5.)*.23+.15;bony(sdTaper(q,vec3(sx,cyy(sx)+hh(sx)-.03,0),vec3(sx-.16,cyy(sx)+hh(sx)+.24-.10*sx,0),.050,.004),8.,d); // crest of the snout
      vec3 w=q-vec3(.54,.200,.405);w.xy=rot(.34)*w.xy;e=sdEll(w,vec3(.150,.038,.050));
      w=q-vec3(.88,.125,.350);w.xy=rot(.26)*w.xy;e=min(e,sdEll(w,vec3(.080,.022,.040)));
      w=q-vec3(.22,.150,.485);w.xy=rot(.36)*w.xy;bony(min(e,sdEll(w,vec3(.075,.022,.040))),3.,d);
    }else{d=m;bid=6.;}
    if(q.x<.3){
      bony(horn(q,vec3(-.22,.46,.27),vec3(-.85,.92,.50),vec3(-1.55,1.06,.62),vec3(-2.25,.86,.58),.150),8.,d);
      bony(horn(q,vec3(-.30,.26,.44),vec3(-.80,.48,.78),vec3(-1.25,.50,.98),vec3(-1.70,.34,1.05),.105),8.,d);
      bony(horn(q,vec3(-.32,-.06,.52),vec3(-.70,-.02,.82),vec3(-1.02,-.10,1.00),vec3(-1.34,-.26,1.08),.085),8.,d);
      sheet(frill(q),d);
    }else d=min(d,q.x+.12);
  }else d=far;
  // the neck
  vec2 g=bez(p);
  if(g.x<2.6&&g.x-2.2<d){
    float t=g.y;vec3 c=mix(mix(A,B,t),mix(B,C,t),t),T=normalize(mix(B-A,C-B,t)),N=cross(HS,T); // N: towards the belly
    vec3 w=p-c;float u=dot(w,N),v=dot(w,HS),s=t*8.2,r=mix(.50,1.12,smoothstep(0.,.62,t));
    w=w-N*u-HS*v;float ex=length(w);e=hide(u,v,s,r);e=length(vec2(max(e+r,0.),ex))-r;
    if(t<.02&&far<.5)d=smin(d,e,.22);else skinOf(e,d);
    if(t>.10)sheet(sail(-u,v,s,r,.95*smoothstep(.08,.30,t)+.02),d);
  }else d=min(d,max(g.x-1.9,.3));
  for(int i=0;i<2;i++){ // loops of its body far behind
    vec3 k=i==0?K1:K2;float R=i==0?2.05:3.1,r=i==0?.78:1.0;vec3 w=p-k;e=length(w)-R-r-.95;
    if(e<.4){if(e-1.<d){w.xz=rot(i==0?.35:-.25)*w.xz;float l=length(w.xy),s=atan(w.y,w.x)*R+20.;skinOf(hide(R-l,w.z,s,r),d);sheet(sail(l-R,w.z,s,r,i==0?.72:.85),d);}}
    else d=min(d,e);
  }
  id=bid;gs=wb.x;gth=wb.y;gr=wb.z;fb=wf.x;fx=wf.y;return d;
}
Mat mat(vec3 p,vec3 n){
  map(p);float i=id;vec3 h=toHead(p);vec3 q=vec3(h.xy,abs(h.z));
  if(i==3.)return Mat(vec3(0),.2,0.,vec3(1.,.60,.16)*15.);
  if(i==4.)return Mat(vec3(.62,.58,.48)*(.75+.5*sat(.5+noise(q*9.))),.32,0.,vec3(0));
  if(i==8.)return Mat(mix(vec3(.10,.085,.085),vec3(.30,.25,.21),sat(.45+fbm(q*vec3(3.,7.,7.),3)))*.9,.36,0.,vec3(0));
  float ex=1e5;
  if(i==2.){float bone=smoothstep(.03,.0,fb),ve=pow(sat(1.-abs(noise(p*3.6))*1.7),7.);skin=(1.-bone)*(.35+.85*smoothstep(.1,1.,fx)+.5*fbm(p*2.2,3))*(1.-.8*ve);
    return Mat(mix(vec3(.040,.032,.058),vec3(.060,.058,.080),bone),.34,0.,vec3(.05,.62,1.)*(.30*ve*(1.-fx)*(1.-bone)+1.1*exp(-pow((fb-.010)/.011,2.))*pow(1.-fx,1.4)));}
  float w=fbm(q*2.6,4);
  if(i==6.||i==7.){
    vec3 j=vec3(rot(OPEN)*(q.xy-HINGE),q.z);
    float in_=i==6.?sdEll(q-vec3(.72,-.26,0),vec3(1.06,.235,.31)):sdEll(j-vec3(.72,.13,0),vec3(.98,.17,.28));
    float dep=sat(1.-q.x/1.5);
    if(in_<.022){float rg=.6+.4*sin(q.x*46.);return Mat(vec3(.16,.07,.09)*rg,.30,0.,vec3(.05,.70,1.)*(.05+2.6*pow(dep,3.2))*(.55+.45*rg));}
    vec3 a=mix(vec3(.052,.060,.092),vec3(.145,.135,.150),smoothstep(-.1,.45,w+.55*smoothstep(.05,.45,q.y)));
    // living light along the lip, under the brow and down the jaw
    vec3 em=vec3(0);float g=0.;
    if(i==6.){float yl=cyy(q.x)-hh(q.x);vec2 o=vec2((fract(q.x/.115)-.5)*.115,q.y-yl-.105);g+=exp(-dot(o,o)/.00022)*step(.35,q.x)*step(q.x,1.5)*step(.1,q.z);
      o=vec2((fract(q.x/.17+.4)-.5)*.17,q.y-yl-.185);g+=.7*exp(-dot(o,o)/.00012)*step(.95,q.x)*step(q.x,1.6)*step(.1,q.z);}
    else{vec2 o=vec2((fract(j.x/.12)-.5)*.12,j.y-jy(j.x)+.03);g+=exp(-dot(o,o)/.00020)*step(.2,j.x)*step(j.x,1.5)*step(.1,j.z);}
    return Mat(a*(1.+.7*w),.30+.16*sat(w+.4),0.,vec3(.07,.78,1.)*g*5.);
  }
  float s=gs,th=gth,r=gr,bel=smoothstep(1.15,.80,abs(th));float m=fbm(vec3(s*1.6,th*1.7,2.),4);
  vec3 a=mix(vec3(.060,.070,.108),vec3(.36,.33,.36),bel*.9)*(1.+.9*m);vec3 e=vec3(0);float g=0.;
  for(int k=0;k<3;k++){float f=float(k),row=1.38+f*.30+.06*sin(s*2.1+f),sp=.21+.07*f;vec2 o=vec2((fract(s/sp+.31*f)-.5)*sp,(abs(th)-row)*r);float z=h11(floor(s/sp+.31*f)*3.+f*9.);g+=exp(-dot(o,o)/mix(.0003,.0016,z*z))*(.35+z);}
  float ln=exp(-pow((abs(th)-1.20-.04*sin(s*1.9))*r/.010,2.));
  e=vec3(.07,.78,1.)*(g*5.5+ln*3.2);
  return Mat(a,.28+.16*sat(m+.4),0.,e);
}
vec3 air_(vec3 rd){ // the sky over the clouds
  float a=max(dot(rd,SUNDIR),0.),y=rd.y;
  vec3 c=mix(vec3(.30,.10,.055),vec3(.040,.026,.110),smoothstep(-.03,.15,y));c=mix(c,vec3(.005,.009,.036),smoothstep(.09,.40,y));
  c+=vec3(1.,.44,.15)*(pow(a,9.)*.17+pow(a,60.)*.50)+vec3(1.,.78,.48)*(pow(a,2200.)*70.+pow(a,320.)*2.0);
  return c;
}
vec3 sky(vec3 rd,bool seen){
  vec3 c=air_(rd);if(!seen)return rd.y<-.02?vec3(.30,.13,.065):c+vec3(.0,.01,.03);
  c+=(stars(rd,.8)+nebula(rd,vec3(.03,.09,.30),vec3(.16,.04,.26),3.3)*.6)*smoothstep(.10,.42,rd.y);
  vec3 md=normalize(vec3(-.335,.395,-.86));float q=acos(clamp(dot(rd,md),-1.,1.)),R=.082; // a moon
  if(q<R){vec3 x=normalize(cross(md,vec3(0,1,0))),y=cross(x,md);vec2 m=vec2(dot(rd,x),dot(rd,y))/R;vec3 nn=vec3(m,sqrt(max(0.,1.-dot(m,m))));float l=pow(sat(dot(nn,normalize(vec3(.12,-.72,.10)))),.8);c=c*.5+vec3(1.,.72,.52)*l*(.8+.5*fbm(nn*3.,4))*.9;}
  return c;
}
const vec3 THROAT=A+HF*.42-HU*.24;
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  if(id==3.)return vec3(0);float i=id;
  vec3 c=sun(p,n,v,m,SUNDIR,.035,vec3(1.,.55,.25)*34.);
  c+=sun(p,n,v,m,vec3(-.50,.60,.62),.25,vec3(.42,.55,1.)*3.4);
  if(bounce_>0)return c;
  c+=sun(p,n,v,m,vec3(.62,.05,.78),.3,vec3(.80,.36,.45)*1.1);
  if(length(p-THROAT)<3.)c+=lamp(p,n,v,m,THROAT,.13,vec3(.10,.78,1.)*2.6);
  if(i==2.)c+=vec3(1.,.27,.09)*.60*max(skin,0.)*shadow(p+SUNDIR*.10,SUNDIR,20.); // light through its skin
  return c;
}
vec4 gas(vec3 p,vec3 rd){return vec4(0);}
#include core
float cloudTop(vec2 x){return -1.75+.70*noise(vec3(x*.17,1.))+.34*noise(vec3(x*.45,3.));}
float cloud(vec3 p,int oct){
  float h=p.y-cloudTop(p.xz);if(h>1.9)return 0.;
  vec2 a=p.xz-vec2(2.9,-1.9),b=p.xz-vec2(-1.5,-4.4),c=p.xz-vec2(-5.2,-3.3);h-=.75*exp(-dot(a,a)*.30)+.55*exp(-dot(b,b)*.45)+.55*exp(-dot(c,c)*.45); // piled up where it breaks through
  vec3 q=p*vec3(.62,.8,.62)+vec3(2.,0,1.);float n=fbm(q+.35*fbm(q*1.6+5.,3),oct);
  return sat((-h*.75+n*1.35)*1.5);
}
vec3 shade(vec2 uv){
  vec3 ro=FROM,rd=look(uv,ro,TO,ZOOM);
  float t;bool hit=march(ro,rd,FAR,t);if(!hit)t=FAR;
  vec3 L=vec3(0),T=vec3(1);float g=.60,mu=dot(rd,SUNDIR);
  float ph=mix(.45,(1.-g*g)/pow(1.+g*g-2.*g*mu,1.5),.55);
  vec3 hazec=mix(vec3(.30,.115,.06),vec3(.05,.035,.10),.45)+vec3(1.,.44,.15)*pow(max(mu,0.),9.)*.22;float s=.6+.35*rnd();vec3 b1=vec3(-5.6,-1.55,-7.4),b2=vec3(4.6,-1.75,-1.5);
  for(int i=0;i<110;i++){
    float dt=.055+s*.021;if(s>t||s>46.||T.g<.01)break;vec3 p=ro+rd*s;
    float d=cloud(p,6);
    if(d>.004){
      float k=0.,ls=.10;for(int j=0;j<6;j++){k+=cloud(p+SUNDIR*ls*(.7+.6*rnd()),4)*ls;ls*=1.75;}
      float lt=exp(-k*2.4)+.24*exp(-k*.55);
      vec3 sc=vec3(1.,.48,.20)*lt*ph*1.05+mix(vec3(.055,.020,.035),vec3(.060,.060,.18),sat(p.y*.55+1.))*.62;
      vec3 q=p-b1;sc+=vec3(.40,.58,1.)*2.4/(dot(q,q)+.16);q=p-b2;sc+=vec3(.35,.50,1.)*.95/(dot(q,q)+.10);
      vec3 al=mix(vec3(1.,.80,.64),vec3(.74,.40,.30),sat(.5+1.3*noise(p*.45+3.)));
      float e=d*2.6;float a=exp(-e*dt);L+=T*al*sc*(1.-a);T*=a;
    }
    float hz=.022*exp(-max(p.y+1.5,0.)*.8);float a=exp(-hz*dt);L+=T*hazec*(1.-a);T*=a;
    s+=dt*(.6+.8*rnd());
  }
  if(T.g>.01)L+=T*(hit?trace(ro,rd,1):sky(rd,true));
  // the glow that rolls out of its throat
  vec3 o=THROAT+HF*.30-HU*.06-ro;float k=dot(o,rd),l=sqrt(max(dot(o,o)-k*k,1e-4));L+=vec3(.05,.55,.85)*.028*(atan((t-k)/l)+atan(k/l))/l*exp(-l*1.1);
  // sparks that drift past
  for(int i=0;i<11;i++){vec3 h=h33(vec3(float(i),6.,2.));vec3 at=vec3(-3.4+6.4*h.x,-1.1+3.0*h.y*h.y,2.9-4.6*h.z);vec3 d=at-ro;float k=dot(d,rd);if(k>t)continue;float l=length(d-rd*k);L+=vec3(.16,.90,1.)*(.00034/(l*l+.00030))*(.4+h.z);}
  vec3 c=L;vec2 u=uv;
#include fg
  return c;
}
