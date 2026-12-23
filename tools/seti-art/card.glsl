// One card: the kit above, and the four pieces that cards.txt gives it.
//@post {"bloom":0.15,"expo":1.15,"sat":1.14}
#define FAR 34.
#define RELAX .8
#define STEPS 150
#define AIR 1
#include light
#include kit
#include def
#ifndef KEY
#define KEY vec3(-.55,.62,.60)
#endif
#ifndef KEYC
#define KEYC vec3(1.,.95,.88)*4.2
#endif
#ifndef RIM
#define RIM vec3(.70,.25,-.70)
#endif
#ifndef RIMC
#define RIMC vec3(.40,.58,1.)*3.2
#endif
#ifndef ENV
#define ENV vec3(.030,.042,.075)
#endif
#ifndef TINT
#define TINT vec3(.50,.36,.22)
#endif
#ifndef FROM
#define FROM vec3(0.,.35,6.)
#endif
#ifndef TO
#define TO vec3(0.,0.,0.)
#endif
#ifndef ZOOM
#define ZOOM 1.9
#endif
#ifndef FOG
#define FOG vec4(0.)
#endif
void scene(vec3 p){
#include map
}
float map(vec3 p){D=1e5;K=1.;id=0.;scene(p);return D;}
void back(inout vec3 c,vec2 u,vec3 rd){
#include bg
}
void front(inout vec3 c,vec2 u){
#include fg
}
Mat mat(vec3 p,vec3 n){map(p);return stuff(id,p,n,TINT);}
vec3 sky(vec3 rd,bool seen){if(seen){vec3 c=vec3(0);back(c,UV,rd);return c;}return ENV*(1.6+rd.y)+KEYC*.30*smoothstep(.55,.95,dot(rd,normalize(KEY)))+RIMC*.16*smoothstep(.55,.95,dot(rd,normalize(RIM)))+KEYC*.10*smoothstep(.25,.6,rd.y)+KEYC*.10*pow(max(dot(rd,normalize(KEY)),0.),6.)+RIMC*.10*pow(max(dot(rd,normalize(RIM)),0.),6.);}
vec3 lights(vec3 p,vec3 n,vec3 v,Mat m){return sun(p,n,v,m,normalize(KEY),.05,KEYC)+sun(p,n,v,m,normalize(RIM),.1,RIMC);}
vec4 gas(vec3 p,vec3 rd){return vec4(0);}
#include core
#ifndef SHIFT
#define SHIFT vec2(0.)
#endif
#ifndef GROW
#define GROW 1.
#endif
vec3 shade(vec2 uv){
  uv=(uv-SHIFT)/GROW;
  UV=uv;vec3 ro=FROM,rd=look(uv,ro,TO,ZOOM);float t;bool hit=march(ro,rd,FAR,t);
#ifdef MASK
  return vec3(hit?1.:0.);
#endif
  vec3 c=trace(ro,rd,1);vec4 f=FOG;if(hit)c=mix(c,f.rgb,1.-exp(-f.a*max(t-4.,0.)));front(c,uv);return c;
}
