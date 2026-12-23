#ifndef STEPS
#define STEPS 170
#endif
#ifndef RELAX
#define RELAX .8
#endif
#ifndef FAR
#define FAR 40.
#endif
#ifndef AIR
#define AIR 20
#endif
#ifndef AIRFAR
#define AIRFAR FAR
#endif
bool march(vec3 ro,vec3 rd,float tmax,out float t){
  t=.004;
  for(int i=0;i<STEPS;i++){float d=map(ro+rd*t);if(d<.0004+t*.00025)return true;t+=d*RELAX;if(t>tmax)return false;}
  return true;
}
float shadow(vec3 p,vec3 l,float tmax){float t=.012;for(int i=0;i<90;i++){float d=map(p+l*t);if(d<.0012)return 0.;t+=max(d*RELAX,.004);if(t>tmax)return 1.;}return 1.;}
vec3 normalAt(vec3 p,float e){vec2 k=vec2(1,-1);return normalize(k.xyy*map(p+k.xyy*e)+k.yyx*map(p+k.yyx*e)+k.yxy*map(p+k.yxy*e)+k.xxx*map(p+k.xxx*e));}
vec3 brdf(vec3 n,vec3 v,vec3 l,Mat m){
  float nl=sat(dot(n,l));if(nl<=0.)return vec3(0);
  vec3 h=normalize(v+l);float a=m.ro*m.ro,nh=sat(dot(n,h)),nv=sat(dot(n,v))+1e-3,vh=sat(dot(v,h));
  float d=a*a/(PI*pow(nh*nh*(a*a-1.)+1.,2.)+1e-5),k=(m.ro+1.)*(m.ro+1.)/8.,g=1./((nv*(1.-k)+k)*(nl*(1.-k)+k));
  vec3 f0=mix(vec3(.045),m.alb,m.metal),F=f0+(1.-f0)*pow(1.-vh,5.);
  return (m.alb*(1.-m.metal)*(1.-F)/PI+F*d*g*.25)*nl;
}
vec3 sun(vec3 p,vec3 n,vec3 v,Mat m,vec3 dir,float soft,vec3 col){vec3 l=normalize(dir+onBall()*soft*pow(rnd(),.333));vec3 b=brdf(n,v,l,m);return max(b.r,max(b.g,b.b))<1e-5?vec3(0):b*col*shadow(p+n*.01,l,FAR);}
vec3 lamp(vec3 p,vec3 n,vec3 v,Mat m,vec3 at,float size,vec3 col){vec3 q=at+onBall()*size*pow(rnd(),.333)-p;float d=length(q);vec3 l=q/d;vec3 b=brdf(n,v,l,m);return max(b.r,max(b.g,b.b))<1e-5?vec3(0):b*col/(d*d+size*size)*shadow(p+n*.01,l,d-size);}
void air(vec3 ro,vec3 rd,float t,inout vec3 L,inout vec3 T){
  float far=min(t,AIRFAR),dt=far/float(AIR),s=dt*rnd();
  for(int i=0;i<AIR;i++){vec4 g=gas(ro+rd*s,rd);float k=exp(-g.a*dt);L+=T*g.rgb*dt*(g.a>1e-4?(1.-k)/(g.a*dt):1.);T*=k;s+=dt;}
}
vec3 trace(vec3 ro,vec3 rd,int bounces){
  vec3 L=vec3(0),T=vec3(1);
  for(int b=0;b<=bounces;b++){
    bounce_=b;float t;bool hit=march(ro,rd,FAR,t);
    if(b==0)air(ro,rd,hit?t:FAR,L,T);
    if(!hit){vec3 e=T*sky(rd,b==0);L+=b==0?e:min(e,vec3(5.));break;}
    vec3 p=ro+rd*t,n=normalAt(p,.0006+t*.0004);if(dot(n,rd)>0.)n=normalize(n-1.05*dot(n,rd)*rd);
    Mat m=mat(p,n);vec3 e=T*(m.emi+lights(p,n,-rd,m));L+=b==0?min(e,vec3(40.)):min(e,vec3(2.5));
    if(b==bounces)break;
    vec3 f0=mix(vec3(.045),m.alb,m.metal),F=f0+(1.-f0)*pow(1.-sat(dot(n,-rd)),5.)*(1.-m.ro);
    float ps=clamp(max(F.r,max(F.g,F.b)),.08,.95);if(m.metal>.98)ps=1.;
    if(rnd()<ps){vec3 r=reflect(rd,n);rd=normalize(r+onBall()*m.ro*m.ro*pow(rnd(),.333));if(dot(rd,n)<=0.)break;T*=F/ps;}
    else{rd=normalize(n+onBall()*.999);T*=m.alb*(1.-m.metal)/(1.-ps);}
    ro=p+n*.006;
  }
  return L;
}
