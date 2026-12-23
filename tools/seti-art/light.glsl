// Light drawn over a picture: glows, rays, dashed courses, waves and signals.
const vec3 CY=vec3(.25,.85,1.),OR=vec3(1.,.50,.14),GR=vec3(.25,1.,.50),PK=vec3(1.,.30,.60),YL=vec3(1.,.80,.30),WH=vec3(1.),VI=vec3(.68,.36,1.),RD=vec3(1.,.18,.12),BL=vec3(.25,.45,1.);
void core_(inout vec3 c,vec2 u,vec2 o,float r,vec3 h){float l=length(u-o)/r;c+=h*(exp(-l*l*6.)*2.2+exp(-l*2.2)*.9)+vec3(1.)*exp(-l*l*22.)*2.;}
void glow(inout vec3 c,vec2 u,vec2 o,float r,vec3 h){float l=length(u-o)/r;c+=h*exp(-l*l*2.);}
void ray(inout vec3 c,vec2 u,vec2 a,vec2 b,float w,vec3 h){vec2 pa=u-a,ba=b-a;float k=dot(pa,ba)/dot(ba,ba);float d=length(pa-ba*sat(k));c+=h*(exp(-d*d/(w*w))+.25*exp(-d/(w*4.)));}
void path(inout vec3 c,vec2 u,vec2 a,vec2 b,vec2 e,vec3 h){ // a dashed course from a by b to e
  float m=1e5,t=0.;vec2 o=a;for(int i=1;i<=24;i++){float k=float(i)/24.;vec2 q=mix(mix(a,b,k),mix(b,e,k),k);vec2 pa=u-o,ba=q-o;float s=sat(dot(pa,ba)/dot(ba,ba));float d=length(pa-ba*s);if(d<m){m=d;t=(float(i)-1.+s)/24.;}o=q;}c+=h*exp(-m*m/.000022)*step(.42,fract(t*18.))*1.3+h*.12*exp(-m*60.);}
void ringo(inout vec3 c,vec2 u,vec2 o,vec2 r,float an,vec3 h){vec2 m=rot(an)*(u-o)/r;float d=abs(length(m)-1.)*min(r.x,r.y);c+=h*(exp(-d*d/.00003)+.15*exp(-d*70.));}
void waves(inout vec3 c,vec2 u,vec2 o,float an,float r,vec3 h){vec2 m=rot(-an)*(u-o);float a=atan(m.y,m.x),l=length(m);float g=smoothstep(.62,.45,abs(a))*step(l,r);float d=abs(fract(l*13.)-.5)/13.;c+=h*g*exp(-d*d/.00004)*(1.-l/r)*1.4*step(.05,l);}
void trace_(inout vec3 c,vec2 u,vec2 o,vec2 b,float k,vec3 h){vec2 m=(u-o)/b;if(abs(m.x)>1.)return;float e=exp(-pow((m.x-.1)*3.2,2.));float y=.10*noise(vec3(m.x*18.,k,1.))+.75*e*sin(m.x*34.+k)*(.6+.5*noise(vec3(m.x*9.,k,3.)));float d=abs(m.y-y)*b.y/(1.+3.*e);c+=h*(exp(-d*d/.00002)+.2*exp(-d*90.));}
