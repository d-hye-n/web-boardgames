//@post {"bloom":0.17,"expo":1.15,"sat":1.1}
#define FAR 46.
#define RELAX .55
#define STEPS 260
#define AIR 26
#define AIRFAR 30.
// a city adrift between the stars, long since asleep
const float LEN=8.5;
const vec3 HOLE=vec3(-2.1,.18,.95);
float deep;
float cellh(vec2 u,float c,float s){vec2 i=floor(u/c);return h33(vec3(i,s)).x;}
float greeble(vec2 u,float s){
  float h=.10*step(.55,cellh(u,.62,s))+.05*step(.5,cellh(u*vec2(.7,1.),.21,s+3.))+.022*step(.45,cellh(u*vec2(.5,1.),.083,s+7.));
  vec2 f=abs(fract(u/vec2(1.24,.62))-.5);h-=.05*step(.47,max(f.x,f.y));return h;
}
float hull(vec3 p){
  float t=p.x/LEN,s=pow(max(1.-t*t,0.),.42)*(1.+.12*t);s=max(s,.02);
  vec3 q=p;q.yz/=s;vec2 a=abs(q.zy);
  float oct=max(max(a.x-.98,a.y-.62),dot(a,vec2(.62,.785))-.86);
  float d=oct*s;
  // three terraces along the back
  float te=max(max(a.x-.52,abs(q.y-.62)-.20),abs(p.x+.4)-5.2);d=min(d,te*s);
  te=max(max(a.x-.26,abs(q.y-.86)-.20),abs(p.x-.3)-3.7);d=min(d,te*s);
  d=max(d,-(sdBox2(vec2(a.x-.99,q.y+.02),vec2(.10,.055))*s)); // the long trench
  return max(d,(abs(p.x)-LEN));
}
float towers(vec3 p){
  float base=.86;if(p.y<.5||p.y>2.6||abs(p.z)>.7||abs(p.x)>6.)return max(max(.45-p.y,p.y-2.7),max(abs(p.z)-.72,abs(p.x)-6.1))+.12;
  float c=.235;vec2 i=floor(p.xz/c),f=p.xz-(i+.5)*c;vec3 h=h33(vec3(i,4.));
  float mid=exp(-pow((i.x*c-.5)/1.5,2.))*1.05+exp(-pow((i.x*c+3.6)/.8,2.))*.5;
  float H=(base-.05)+(.12+.95*mid*h.x*h.x+.18*h.z)*(1.-.75*pow(abs(i.y*c+c*.5)/.7,1.6));
  float w=c*(.24+.18*h.y);float d=max(max(abs(f.x),abs(f.y))-w,p.y-H);
  float w2=w*.62;d=min(d,max(max(abs(f.x),abs(f.y))-w2,p.y-H-.16*h.x));
  d=min(d,max(length(f)-.006,p.y-H-.42*h.x*h.x)); // aerials
  return min(max(d,.4-p.y),c*.55-max(abs(f.x),abs(f.y))+.05);
}
float map(vec3 p){
  float d=hull(p);deep=-d;
  if(d<.35){float t=p.x/LEN,s=pow(max(1.-t*t,.0),.42);vec2 a=abs(p.zy/max(s,.05));float g=a.y>.6&&a.x<.98?greeble(p.xz,1.):greeble(p.xy+vec2(0.,.0),2.);d-=g*.55*smoothstep(.02,.2,s);}
  d=min(d,towers(p));
  // the wound in its side
  vec3 q=p-HOLE;float cut=length(q*vec3(.72,1.05,.95))-.86-.30*fbm(p*1.9,4)-.12*noise(p*6.);
  float ribs=max(max(abs(mod(p.x,.34)-.17)-.022,abs(length(p.yz*vec2(1.,.8))-.62)-.05),cut-.2);
  float decks=max(max(abs(mod(p.y+.06,.27)-.135)-.013,hull(p)+.06),cut-.2+.25*noise(p*3.));
  d=max(d,-cut);d=min(d,max(min(ribs,decks),p.z-1.2));
  float core=length((p-vec3(HOLE.x,.05,0))*vec3(.35,1.,1.))-.17;d=min(d,core);
  // wreckage
  vec3 w=p-HOLE-vec3(.2,.1,1.35);if(length(w)<2.6){vec3 i=floor(w/.62);vec3 f=w-(i+.5)*.62;vec3 h=h33(i+2.);if(h.x<.42&&length((i+.5)*.62*vec3(.7,1.,1.))<1.6){f-=(h-.5)*.26;f.xy=rot(h.y*6.)*f.xy;f.yz=rot(h.z*6.)*f.yz;d=min(d,sdBox(f,vec3(.085,.03,.05)*(.35+1.2*h.z)));}else d=min(d,.17+.0*h.x);}
  return d;
}
Mat mat(vec3 p,vec3 n){
  float core=length((p-vec3(HOLE.x,.05,0))*vec3(.35,1.,1.))-.17;if(core<.01)return Mat(vec3(0),1.,0.,vec3(.16,1.,.58)*15.);
  float in_=length((p-HOLE)*vec3(.72,1.05,.95));
  vec3 e=vec3(0);float w=fbm(p*3.,4);
  if(in_>1.05){
    vec2 u=abs(n.y)>.6?p.xz:abs(n.x)>.6?p.zy:p.xy;vec2 c=vec2(.052,.040);vec2 i=floor(u/c),f=abs(fract(u/c)-.5);
    vec3 h=h33(vec3(i,floor(p.z*3.)));float area=smoothstep(.02,.36,noise(vec3(p.x*.9,p.y*2.,3.)))+(p.y>.95?.65:0.);
    if(abs(n.y)<.5&&h.x<.20*area&&max(f.x*1.1,f.y)<.27)e=mix(vec3(1.,.60,.24),vec3(.24,1.,.72),step(.72,h.y))*(1.6+5.*h.z*h.z);
  }else e=vec3(.06,.8,.42)*.10*smoothstep(1.2,.3,in_);
  return Mat(vec3(.085,.095,.105)*(1.+.7*w),.42+.2*w,.55,e);
}
vec3 bg(vec3 rd){
  vec3 s=normalize(vec3(.70,.235,-.70));float a=max(dot(rd,s),0.);
  vec3 c=nebula(rd,vec3(.015,.19,.27),vec3(.05,.05,.30),9.3)*.62;
  c+=vec3(.50,.82,1.)*(pow(a,9000.)*40.+pow(a,420.)*1.3+pow(a,40.)*.22+pow(a,9.)*.06);
  return c;
}
vec3 sky(vec3 rd,bool seen){return bg(rd)+(seen?stars(rd,1.):vec3(0));}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){
#ifdef SPRITE
  vec3 c=sun(p,n,v,m,vec3(.35,.85,.45),.05,vec3(.85,.95,1.05)*22.)+sun(p,n,v,m,vec3(-.6,.3,.7),.25,vec3(.20,.46,.62)*7.);
#else
  vec3 c=sun(p,n,v,m,vec3(.78,.62,-.30),.03,vec3(.70,.93,1.1)*17.)+sun(p,n,v,m,vec3(-.45,.75,.8),.25,vec3(.20,.36,.62)*1.5);
#endif
  if(length(p-HOLE)<3.6)c+=lamp(p,n,v,m,vec3(HOLE.x+(rnd()-.5)*.8,.05,.35),.12,vec3(.14,1.,.55)*7.);
  return c;
}
vec4 gas(vec3 p,vec3 rd){
  vec3 q=p-HOLE;float l=length(q*vec3(.7,1.,.8));
  float n=.5+.5*fbm(p*1.4,3);vec3 e=vec3(.10,1.,.52)*.20*exp(-l*1.5)*n*n*(p.z>.1?1.:.2);
  float a=max(dot(rd,normalize(vec3(.70,.235,-.70))),0.);
  return vec4(e*1.5+vec3(.05,.13,.22)*.013*(.35+4.*pow(a,6.)),.012+.05*exp(-l*1.5));
}
#include core
vec3 shade(vec2 uv){
#ifdef SPRITE // the small ship on the map: seen whole, with nothing around it
  vec3 ro=vec3(-9.,5.2,22.),ta=vec3(-.1,.22,0);vec3 rd=look(uv,ro,ta,3.05);float t;bool hit=march(ro,rd,FAR,t);
  #ifdef MASK
  return vec3(hit?1.:0.);
  #endif
  return hit?trace(ro,rd,2):vec3(0);
#else
  vec3 ro=vec3(-7.0,.95,5.7),ta=vec3(-.75,.42,0);vec3 rd=look(uv,ro,ta,1.30);
  return trace(ro,rd,2);
#endif
}
