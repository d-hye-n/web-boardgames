//@post {"bloom":0.15,"expo":1.42,"sat":1.16}
#define FAR 46.
#define RELAX .62
#define STEPS 300
#define AIR 24
#define AIRFAR 34.
// a city adrift between the stars: asleep, with its lamps still burning
#include light
#include def
#ifndef FROM
#define FROM vec3(-11.6,2.35,10.6)
#define TO vec3(-1.75,.50,0)
#define ZOOM 1.50
#endif
#ifndef DIM
#define DIM 1.
#endif
#ifndef PSIZE
#define PSIZE .8
#endif
#ifndef PROBE
#define PROBE vec3(-5.3,-.50,5.3)
#endif
const float TIER=.21;
const vec3 GATE=vec3(-2.6,-.52,1.72);
const vec3 STAR=normalize(vec3(.605,.085,-.785));
const vec3 SHIP=PROBE;
float ell2(vec2 p,vec2 r){float a=length(p/r),b=length(p/(r*r));return b<1e-4?-min(r.x,r.y):a*(a-1.)/b;}
float ringed(vec3 p,float k){ // storey k: below the deck they shrink to a keel, above it to a hill
  float y=(k+.5)*TIER;vec2 r;
  if(k<0.){float s=sqrt(max(1.-pow(-(k+.5)*TIER/2.75,1.35),.0));if(s<.05)return 9.;r=vec2(8.6*pow(s,.72),2.05*s);}
  else{if(k>3.5)return 9.;r=vec2(6.3-1.35*k,1.55-.34*k);p.x-=.25*k;}
  float e=ell2(p.xz,r);
  float d=max(e,abs(p.y-y)-TIER*.5);
  return min(d,max(e-.045,abs(p.y-y-TIER*.42)-.016)); // the lip of the storey
}
float ground(vec2 u){float g=0.;for(int i=0;i<4;i++){float k=float(i);if(ell2(vec2(u.x-.25*k,u.y),vec2(6.3-1.35*k,1.55-.34*k))<0.)g=(k+1.)*TIER;}return g;}
float block(vec3 p,float c,float sd,float tall){
  vec2 i=floor(p.xz/c),m=(i+.5)*c,f=p.xz-m;vec3 h=h33(vec3(i,sd));
  float edge=ell2(m,vec2(7.9,1.86));float gap=c*.5-max(abs(f.x),abs(f.y))+.03;
  if(edge>-.1||h.z<.16)return max(gap,p.y-3.6);
  float mid=exp(-pow((m.x-.5)/2.3,2.))+.35*exp(-pow((m.x+4.6)/.9,2.));
  float H=ground(m)+(.04+.13*h.y+tall*mid*h.x*h.x)*(1.-.45*abs(m.y)/1.8);
  float w=c*(.27+.13*h.z);float d=max(max(abs(f.x),abs(f.y))-w,p.y-H);
  d=min(d,max(max(abs(f.x),abs(f.y))-w*.6,p.y-H-.45*tall*h.x*h.y*mid-.03));
  return min(max(d,-p.y-.1),gap);
}
float spire(vec3 p,vec2 at,float H,float r){
  vec3 q=p-vec3(at.x,.5,at.y);float y=q.y/H;if(y>1.35)return length(q-vec3(0,H*1.3,0));
  float st=r*(1.-.24*floor(clamp(y,0.,.99)*4.));vec2 a=abs(q.xz);float o=max(max(a.x,a.y),dot(a,vec2(.7071)));
  float d=max(o-st,abs(q.y-H*.5)-H*.5);
  d=min(d,max(length(q.xz)-.012,abs(q.y-H*1.1)-H*.22));
  return d*.8;
}
vec4 dome(int i){return i==0?vec4(-4.35,.18,.25,.62):i==1?vec4(3.95,.20,.35,.56):i==2?vec4(-6.35,-.02,.0,.50):vec4(5.95,.0,.1,.42);}
float glass;
float probe(vec3 p){
  p-=SHIP;p.xz=rot(.5)*p.xz;p.xy=rot(-.12)*p.xy;p/=PSIZE;
  float d=sdBox(p,vec3(.10,.065,.065))-.008;
  d=min(d,sdBox(p-vec3(-.02,0,0),vec3(.045,.004,.36)));
  d=min(d,max(abs(length(p-vec3(.24,.0,0))-.14)-.006,p.x-.17));
  d=min(d,sdCap(p,vec3(-.1,.02,0),vec3(-.34,.12,0),.005));
  return d*PSIZE;
}
float map(vec3 p){
  float k=floor(p.y/TIER),d=9.;
  for(int i=-1;i<=1;i++)d=min(d,ringed(p,k+float(i)));
  d=min(d,max(max(ell2(p.xz,vec2(8.6,2.05)),abs(p.y+.95)-1.8),0.)+.28); // storeys further off
  // ribs along the hull
  if(p.y<0.&&d<.3){float rb=abs(mod(p.x,.78)-.39)-.045;d=min(d,max(d-.055,rb));}
  if(p.y>-.2){
    float up=max(p.y-4.7,ell2(p.xz,vec2(8.2,2.)));
    if(up>.4)d=min(d,up);
    else{
      d=min(d,block(p,.32,3.,1.55));d=min(d,block(p+vec3(.11,0,.07),.17,8.,.42));
      d=min(d,spire(p,vec2(.55,-.05),3.1,.30));d=min(d,spire(p,vec2(1.55,.12),2.0,.22));d=min(d,spire(p,vec2(-.6,.16),2.2,.21));
      d=min(d,spire(p,vec2(-1.55,-.12),1.15,.16));d=min(d,spire(p,vec2(2.45,-.1),1.1,.15));
      glass=9.;
      for(int i=0;i<4;i++){vec4 o=dome(i);vec3 q=p-o.xyz;float s=length(q*vec3(1.,1.12,1.))-o.w;d=max(d,-s-.02);glass=min(glass,s);d=min(d,max(length(vec2(length(q.xz)-o.w,q.y-.02))-.045,-9.));}
      d=min(d,glass);
    }
  }
  // masts under the keel
  if(p.y<-.9){vec3 q=p;float c=clamp(round((q.x-.4)/1.15),-1.,1.);q.x-=.4+c*1.15;float L=.75-.13*abs(c);d=min(d,max(length(q.xz)-.05*sat((q.y+2.45+L)/L),abs(q.y+2.45)-L)*.8);}
  // the gate in its side
  vec3 g=p-GATE;float r=length(g.xy);
  if(r<1.4&&g.z>-1.4&&g.z<1.){
    d=max(d,-max(r-.60,-g.z-.95));
    float w=min(length(vec2(r-.66,g.z-.10))-.075,length(vec2(r-.82,g.z+.0))-.035);
    for(int i=0;i<3;i++)w=min(w,length(vec2(r-.56,g.z+.2+.24*float(i)))-.032);
    float a=atan(g.y,g.x);w=min(w,max(abs(mod(a,TAU/12.)-TAU/24.)*r-.035,max(abs(r-.74)-.13,abs(g.z-.06)-.08)));
    d=min(d,w);d=min(d,max(r-.6,abs(g.z+.95)-.02));
  }
  d=min(d,length(p-SHIP)<.9?probe(p):length(p-SHIP)-.6);
  return d;
}
Mat mat(vec3 p,vec3 n){
  if(length(p-SHIP)<.6){vec3 q=p-SHIP;return Mat(vec3(.75,.62,.36),.35,.6,vec3(1.,.72,.35)*(length(q)<.05?.5:.04));}
  vec3 g=p-GATE;float r=length(g.xy);
  if(r<.62&&g.z<-.88&&g.z>-1.1){float a=atan(g.y,g.x);float f=.55+.45*step(.5,fract(r*7.))*step(.25,fract(a/TAU*18.+floor(r*7.)*.37));return Mat(vec3(0),1.,0.,vec3(.16,1.,.60)*(3.+13.*f*exp(-r*2.2)));}
  bool lens=false;for(int i=0;i<4;i++){vec4 o=dome(i);if(abs(length((p-o.xyz)*vec3(1.,1.12,1.))-o.w)<.006){lens=true;
    vec3 q=(p-o.xyz)/o.w;float a=atan(q.z,q.x);float bar=max(step(.90,abs(fract(a/TAU*14.)-.5)*2.),step(.88,abs(fract(q.y*3.6)-.5)*2.));
    vec3 in_=mix(vec3(.10,.80,.46),vec3(.55,.95,.45),sat(.5+noise(q*6.)))*(.35+.75*sat(1.-q.y))*(.75+.5*noise(q*11.));
    return Mat(vec3(.10,.16,.16),bar>.5?.4:.07,bar>.5?.8:.0,bar>.5?vec3(0):in_*1.9);}}
  float w=fbm(p*2.4,4);vec3 e=vec3(0);
  float pan=h31(vec3(floor(p.x/.37),floor(p.y/TIER),floor(p.z/.41)));
  if(abs(n.y)<.5){
    vec2 u=abs(n.x)>.7?p.zy:p.xy;vec2 c=p.y>0.?vec2(.046,.052):vec2(.058,TIER*.333);vec2 i=floor(u/c),f=abs(fract(u/c)-.5);
    vec3 h=h33(vec3(i,floor(p.z*2.5)));
    float town=p.y>0.?(.10+.34*smoothstep(-.25,.35,noise(vec3(p.xz*1.1,4.)))):.40*smoothstep(-1.5,-.1,p.y)*smoothstep(-.25,.3,noise(vec3(p.x*.8,floor(p.y/TIER)*1.7,2.)));
    if(h.x<town&&f.x<.30&&f.y<.26)e=mix(vec3(1.,.62,.27),vec3(.45,.95,1.),step(.86,h.y))*(.5+4.6*h.z*h.z*h.z);
    if(p.y<-.06&&p.y>-.085&&fract(p.x/.39)>.12)e=vec3(1.,.68,.34)*2.6;
  }else if(n.y>.5&&p.y>-.05&&p.y<1.){ // lamps along the avenues
    vec2 c=vec2(.15);vec2 f=abs(fract(p.xz/c)-.5);if(h31(vec3(floor(p.xz/c),5.))<.30&&max(f.x,f.y)<.13)e=vec3(1.,.70,.35)*3.;
  }
  vec3 al=mix(vec3(.20,.235,.25),vec3(.33,.31,.27),pan*.6)*(1.+.55*w);
  return Mat(al,.42+.2*w,.45,e);
}
vec3 sky(vec3 rd,bool seen){
  float a=max(dot(rd,STAR),0.);
  vec3 c=nebula(rd,vec3(.03,.34,.42),vec3(.10,.07,.36),9.3)*.60+vec3(.001,.004,.007);
  c+=vec3(.62,.90,1.)*(pow(a,7000.)*46.+pow(a,420.)*1.5+pow(a,45.)*.30+pow(a,10.)*.07);
  return c*DIM+(seen?stars(rd,.55):vec3(0));
}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
  vec3 c=sun(p,n,v,m,vec3(.62,.62,-.42),.04,vec3(1.,.93,.80)*17.)
    +sun(p,n,v,m,vec3(-.75,.42,.62),.30,vec3(.36,.62,.82)*4.6)
    +sun(p,n,v,m,vec3(.1,-.8,.6),.5,vec3(.10,.34,.36)*1.4);
  c*=DIM;if(length(p-GATE)<3.4)c+=lamp(p,n,v,m,GATE+vec3(0,0,.35),.2,vec3(.14,1.,.58)*3.2);
  return c;
}
vec4 gas(vec3 p,vec3 rd){
  vec3 q=p-GATE-vec3(0,0,.35);float r=length(q.xy);
  float beam=exp(-pow(r/(.42+.16*max(q.z,0.)),2.)*1.6)*smoothstep(-.6,.1,q.z)*exp(-max(q.z,0.)*.62);
  float n=.6+.6*fbm(p*1.7,3);float a=max(dot(rd,STAR),0.);
  return vec4(vec3(.10,1.,.56)*.22*beam*n+vec3(.06,.16,.22)*.007*(.3+4.*pow(a,9.)),.008+.05*beam);
}
#include core
vec3 shade(vec2 uv){
#ifdef SPRITE // the small ship on the map: seen whole, with nothing around it
  vec3 ro=vec3(-9.,5.2,22.),ta=vec3(-.75,.62,0);vec3 rd=look(uv,ro,ta,2.5);float t;bool hit=march(ro,rd,FAR,t);
  #ifdef MASK
  return vec3(hit?1.:0.);
  #endif
  return hit?trace(ro,rd,2):vec3(0);
#else
  vec3 ro=FROM,rd=look(uv,ro,TO,ZOOM);vec3 c=trace(ro,rd,2);vec2 u=uv;
#include fg
  return c;
#endif
}
