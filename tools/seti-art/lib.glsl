#define PI 3.14159265359
#define TAU 6.28318530718
uint rs_; // random numbers for this sample
uint pcg(uint v){uint s=v*747796405u+2891336453u;uint w=((s>>((s>>28u)+4u))^s)*277803737u;return (w>>22u)^w;}
void seed(vec2 p,float s){rs_=pcg(uint(p.x)+pcg(uint(p.y)+pcg(uint(s))));}
float rnd(){rs_=pcg(rs_);return float(rs_)/4294967295.;}
float h11(float p){return fract(sin(p*127.1)*43758.5453);}
uint hu(ivec3 q){return pcg(uint(q.x)+pcg(uint(q.y)+pcg(uint(q.z))));}
float h31(vec3 p){return float(hu(ivec3(floor(p))))/4294967295.;}
float h21(vec2 p){return h31(vec3(p,17.));}
vec3 h33(vec3 p){ivec3 q=ivec3(floor(p));uint a=hu(q);uint b=pcg(a);uint c=pcg(b);return vec3(a,b,c)/4294967295.;}
mat2 rot(float a){float c=cos(a),s=sin(a);return mat2(c,s,-s,c);}
float sat(float x){return clamp(x,0.,1.);}
vec3 sat(vec3 x){return clamp(x,0.,1.);}
// gradient noise, -1 to 1
float noise(vec3 p){
  vec3 i=floor(p),f=p-i,u=f*f*f*(f*(f*6.-15.)+10.);
  #define G(o) dot(h33(i+o)*2.-1.,f-o)
  return 1.15*mix(mix(mix(G(vec3(0,0,0)),G(vec3(1,0,0)),u.x),mix(G(vec3(0,1,0)),G(vec3(1,1,0)),u.x),u.y),
    mix(mix(G(vec3(0,0,1)),G(vec3(1,0,1)),u.x),mix(G(vec3(0,1,1)),G(vec3(1,1,1)),u.x),u.y),u.z);
}
const mat3 M3=mat3(0.,.8,.6,-.8,.36,-.48,-.6,-.48,.64);
float fbm(vec3 p,int n){float a=.5,s=0.,w=0.;for(int i=0;i<n;i++){s+=a*noise(p);w+=a;a*=.5;p=M3*p*2.03+3.1;}return s/w;}
float ridge(vec3 p,int n){float a=.5,s=0.,w=0.;for(int i=0;i<n;i++){float v=1.-abs(noise(p));s+=a*v*v;w+=a;a*=.5;p=M3*p*2.07+1.7;}return s/w;}
float smin(float a,float b,float k){float h=max(k-abs(a-b),0.)/k;return min(a,b)-h*h*k*.25;}
float smax(float a,float b,float k){return -smin(-a,-b,k);}
float sdBox(vec3 p,vec3 b){vec3 q=abs(p)-b;return length(max(q,0.))+min(max(q.x,max(q.y,q.z)),0.);}
float sdBox2(vec2 p,vec2 b){vec2 q=abs(p)-b;return length(max(q,0.))+min(max(q.x,q.y),0.);}
float sdCap(vec3 p,vec3 a,vec3 b,float r){vec3 pa=p-a,ba=b-a;return length(pa-ba*sat(dot(pa,ba)/dot(ba,ba)))-r;}
// a capsule that gets thinner
float sdTaper(vec3 p,vec3 a,vec3 b,float r1,float r2){vec3 pa=p-a,ba=b-a;float h=sat(dot(pa,ba)/dot(ba,ba));return length(pa-ba*h)-mix(r1,r2,h);}
float sdEll(vec3 p,vec3 r){float k0=length(p/r),k1=length(p/(r*r));return k0<1e-4?-min(r.x,min(r.y,r.z)):k0*(k0-1.)/k1;}
float sdTorus(vec3 p,vec2 t){return length(vec2(length(p.xz)-t.x,p.y))-t.y;}
float sdCyl(vec3 p,float r,float h){vec2 d=abs(vec2(length(p.xz),p.y))-vec2(r,h);return min(max(d.x,d.y),0.)+length(max(d,0.));}
// stars in a direction: many faint ones, few bright ones
vec3 stars(vec3 d,float amount){
  vec3 c=vec3(0);
  for(int l=0;l<4;l++){
    float k=55.+float(l)*62.;vec3 q=d*k;vec3 i=floor(q);vec3 r=h33(i+float(l)*71.);
    if(r.x<amount*.019){vec3 at=i+.3+.4*h33(i+13.);float e=length(q-at)/k*820.;float m=pow(r.y,6.);
      c+=(m*5.*exp(-e*e*1.1)+.42*exp(-e*e*1.4)+m*m*.45*exp(-e*.75))*mix(vec3(1.,.72,.5),vec3(.55,.76,1.),r.z);}
  }
  return c;
}
// clouds of gas far behind everything: two colours and dark dust
vec3 nebula(vec3 d,vec3 a,vec3 b,float sd){
  vec3 q=d*1.6+sd;vec3 w=vec3(fbm(q+1.3,5),fbm(q+7.1,5),fbm(q+4.7,5));
  float n=fbm(q*1.2+w*1.5,7),m=fbm(q*.9-w*1.1+9.,6),dust=fbm(q*2.1+w*2.+5.,6);
  float A=smoothstep(-.12,.62,n),B=smoothstep(-.1,.6,m);
  vec3 c=a*A*A+b*B*B+(a+b)*.5*pow(A*B,2.)*2.5;
  return c*mix(.18,1.,smoothstep(-.3,.25,dust));
}
vec3 look(vec2 uv,vec3 ro,vec3 ta,float zoom){vec3 f=normalize(ta-ro),r=normalize(cross(f,vec3(0,1,0))),u=cross(r,f);return normalize(uv.x*r+uv.y*u+zoom*f);}
float ggx(vec3 n,vec3 v,vec3 l,float ro,float f0){
  vec3 h=normalize(v+l);float a=ro*ro,nh=sat(dot(n,h)),nv=sat(dot(n,v))+1e-3,nl=sat(dot(n,l)),vh=sat(dot(v,h));
  float d=a*a/(PI*pow(nh*nh*(a*a-1.)+1.,2.)+1e-5),k=(ro+1.)*(ro+1.)/8.,g=(nv/(nv*(1.-k)+k))*(nl/(nl*(1.-k)+k));
  return d*g*(f0+(1.-f0)*pow(1.-vh,5.))/(4.*nv+1e-3); // already times n.l
}
vec3 onBall(){float z=rnd()*2.-1.,a=rnd()*TAU,r=sqrt(1.-z*z);return vec3(r*cos(a),r*sin(a),z);}
int bounce_; // nought for what the eye sees itself
struct Mat{vec3 alb;float ro;float metal;vec3 emi;};
float shadow(vec3 p,vec3 l,float tmax); vec3 normalAt(vec3 p,float e);
vec3 sun(vec3 p,vec3 n,vec3 v,Mat m,vec3 dir,float soft,vec3 col); vec3 lamp(vec3 p,vec3 n,vec3 v,Mat m,vec3 at,float size,vec3 col);
float map(vec3 p); Mat mat(vec3 p,vec3 n); vec3 sky(vec3 rd,bool seen); vec3 lights(vec3 p,vec3 n,vec3 v,Mat m); vec4 gas(vec3 p,vec3 rd);
