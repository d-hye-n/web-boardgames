// The parts that the card pictures are put together from. A part is about one
// unit in radius (things that stand on the ground: feet at nought) and adds
// itself to the scene; AT() places it.
float D,K,id;vec2 UV;
void T(float e,float i){e*=K;if(e<D){D=e;id=i;}}
#define AT(x,y,z,k,ry,rx,rz,part) {vec3 q=p-vec3(x,y,z);float b_=length(q)-(k)*2.1;if(b_>.35){D=min(D,b_);}else{K=k;q/=K;q.xz=rot(ry)*q.xz;q.yz=rot(rx)*q.yz;q.xy=rot(rz)*q.xy;part;K=1.;}}
#define WHITE 1.
#define FOIL 2.
#define DARK 3.
#define CELL 4.
#define SILVER 5.
#define ROCK 6.
#define WARM 7.
#define CYAN 8.
#define ORANGE 9.
#define BLACK 10.
#define STONE 11.
#define ICE 12.
#define RED 13.
#define WOOD 14.
#define PAPER 15.
#define SKIN 16.
#define LEAF 17.
#define GLASS 18.
#define SAND 19.
#define GOLD 20.
#define FIRE 21.
#define VISOR 22.
#define CLOTH 23.
#define LIGHT 24.
#define VIOLET 25.
#define SCREEN 26.
#define PINK 27.
#define YELLOW 28.
#define BLUE 29.
#define WATER 30.
#define CITY 31.
#define GREEN 32.
#define HIDE 33.
#define EGG 34.
float bx(vec3 p,vec3 b,float r){return sdBox(p,b-r)-r;}
float cyY(vec3 p,float r,float h){return sdCyl(p,r,h);}
float cyX(vec3 p,float r,float h){return sdCyl(p.yxz,r,h);}
float cyZ(vec3 p,float r,float h){return sdCyl(p.xzy,r,h);}
float cone(vec3 p,float r1,float r2,float h){float t=sat((p.y+h)/(2.*h));return max(length(p.xz)-mix(r1,r2,t),abs(p.y)-h)*.8;}
// ---- in space
void dishy(vec3 p){ // a dish that looks up
  float r=length(p.xz),y=.42*r*r;T(max(abs(p.y-y)*.75-.018,r-1.),WHITE);
  for(int i=0;i<3;i++){float a=float(i)*TAU/3.;T(sdCap(p,vec3(cos(a)*.75,.24,sin(a)*.75),vec3(0,.80,0),.014),DARK);}
  T(cyY(p-vec3(0,.80,0),.07,.07),DARK);T(cyY(p+vec3(0,.10,0),.16,.10),DARK);
}
void panel(vec3 p,vec2 b){T(bx(p,vec3(b,.018),.008),CELL);}
void probe(vec3 p){ // a deep space probe with a big dish
  vec3 q=p;q.xy=rot(-.9)*q.xy;float k=K;K=k*.72;dishy(q/.72);K=k;
  T(bx(q+vec3(0,.24,0),vec3(.26,.15,.26),.03),FOIL);
  T(sdCap(p,vec3(.1,-.2,.1),vec3(1.5,-.75,.3),.022),DARK);T(bx(p-vec3(1.5,-.75,.3),vec3(.10,.07,.07),.02),WHITE);
  T(sdCap(p,vec3(-.1,-.15,-.1),vec3(-1.0,-.95,.0),.022),DARK);T(sdCap(p,vec3(-.80,-.75,.0),vec3(-1.15,-1.10,.0),.085),DARK);
}
void satl(vec3 p){ // a satellite with wings
  T(bx(p,vec3(.24,.32,.24),.03),FOIL);T(bx(p-vec3(0,.36,0),vec3(.17,.05,.17),.02),WHITE);
  vec3 q=vec3(abs(p.x)-1.02,p.yz);panel(q,vec2(.62,.27));T(sdCap(q,vec3(-.8,0,0),vec3(-.6,0,0),.025),DARK);
  float k=K;K=k*.36;vec3 d=(p-vec3(0,-.30,.30))/.36;d.yz=rot(1.2)*d.yz;dishy(d);K=k;
}
void cube(vec3 p){T(bx(p,vec3(.34),.03),DARK);T(bx(p,vec3(.30,.30,.355),.01),CELL);T(bx(p,vec3(.355,.30,.30),.01),CELL);T(cyZ(p-vec3(0,0,.36),.13,.03),GLASS);for(int i=0;i<4;i++){vec2 s=vec2(i%2*2-1,i/2*2-1);T(sdCap(p,vec3(s*.3,-.3),vec3(s*.95,-.75),.012),SILVER);}}
void flame(vec3 p,float r,float h){ // burns downward from nought
  float t=sat(-p.y/h);T((max(length(p.xz)-r*(.75+.5*t)*pow(1.-t,.6)+.05*r*noise(p*9./r*.3),max(p.y,-p.y-h)))*.6,FIRE);
}
void rocket(vec3 p,int boosters){ // stands from -1.5 to 1.6
  T(cyY(p-vec3(0,-.25,0),.20,1.10)-.0,WHITE);T(sdEll(p-vec3(0,.85,0),vec3(.20,.70,.20)),WHITE);T(cyY(p-vec3(0,.30,0),.206,.05),DARK);T(cyY(p-vec3(0,-.55,0),.206,.09),ORANGE);
  for(int i=0;i<boosters;i++){float a=float(i)*TAU/float(boosters)+.5;vec3 q=p-vec3(cos(a)*.33,-.65,sin(a)*.33);T(cyY(q,.125,.70),WHITE);T(sdEll(q-vec3(0,.70,0),vec3(.125,.28,.125)),ORANGE);T(cone(q+vec3(0,.78,0),.13,.06,.08),DARK);}
  T(cone(p+vec3(0,1.42,0),.17,.08,.08),DARK);
}
void ship(vec3 p){ // a tall steel ship with flaps
  T(sdCap(p,vec3(0,-1.1,0),vec3(0,.75,0),.30),SILVER);T(sdEll(p-vec3(0,.85,0),vec3(.30,.70,.30)),SILVER);
  vec3 q=vec3(abs(p.x),p.yz);vec2 w=q.xy-vec2(.30,-1.0);T(max(max(abs(q.z)-.03,w.x-.32+.45*w.y),max(-w.x,max(-w.y-.3,w.y-.55))),BLACK);
  w=q.xy-vec2(.24,1.0);T(max(max(abs(q.z)-.025,w.x-.24+.4*w.y),max(-w.x-.1,max(-w.y-.12,w.y-.35))),BLACK);
}
void booster(vec3 p){ // the first stage comes back on its legs, feet at -1.5
  T(cyY(p-vec3(0,.1,0),.17,1.25),WHITE);T(cyY(p-vec3(0,1.28,0),.175,.14),BLACK);T(cyY(p+vec3(0,1.05,0),.176,.10),BLACK);
  for(int i=0;i<4;i++){float a=float(i)*TAU/4.+.6;vec2 e=vec2(cos(a),sin(a));T(sdTaper(p,vec3(e.x*.16,-.75,e.y*.16),vec3(e.x*.66,-1.48,e.y*.66),.045,.03),DARK);T(bx(p-vec3(e.x*.27,1.18,e.y*.27),vec3(.09,.02,.09),.01),DARK);}
  T(cone(p+vec3(0,1.22,0),.15,.08,.06),DARK);
}
void lander(vec3 p){ // feet at -.75
  T(bx(p,vec3(.42,.20,.42),.10),FOIL);T(bx(p-vec3(0,.32,0),vec3(.27,.17,.27),.08),WHITE);T(cone(p+vec3(0,.28,0),.17,.07,.09),DARK);
  vec3 q=vec3(abs(p.x),p.y,abs(p.z));T(sdCap(q,vec3(.36,.0,.36),vec3(.68,-.70,.68),.03),SILVER);T(sdCap(q,vec3(.30,-.2,.30),vec3(.60,-.52,.60),.018),SILVER);T(cyY(q-vec3(.70,-.73,.70),.13,.02),FOIL);
  float k=K;K=k*.22;vec3 d=(p-vec3(.12,.72,0))/.22;d.xy=rot(.5)*d.xy;dishy(d);K=k;T(cyY(p-vec3(-.15,.62,0),.012,.22),DARK);
}
void rover(vec3 p){ // wheels at nought, looks to the right
  T(bx(p-vec3(0,.46,0),vec3(.52,.13,.32),.04),WHITE);T(bx(p-vec3(-.45,.58,0),vec3(.16,.14,.16),.03),DARK);
  vec3 q=vec3(p.xy,abs(p.z));for(int i=0;i<3;i++){vec3 w=q-vec3(-.55+.55*float(i),.18,.44);float a=atan(w.y,w.x);T(max(cyZ(w,.18+.010*sin(a*18.),.085),-cyZ(w-vec3(0,0,.1),.12,.06)),DARK);T(cyZ(w,.05,.09),SILVER);}
  T(sdCap(q,vec3(-.55,.18,.36),vec3(-.27,.42,.34),.025),SILVER);T(sdCap(q,vec3(-.27,.42,.34),vec3(.0,.18,.36),.025),SILVER);T(sdCap(q,vec3(-.1,.44,.34),vec3(.55,.18,.36),.025),SILVER);
  T(cyY(p-vec3(.36,.85,.12),.032,.30),WHITE);T(bx(p-vec3(.40,1.20,.12),vec3(.12,.075,.17),.02),WHITE);T(cyX(p-vec3(.52,1.20,.12),.05,.02),GLASS);
  T(sdCap(p,vec3(.5,.46,-.1),vec3(.95,.62,-.1),.03),SILVER);T(sdCap(p,vec3(.95,.62,-.1),vec3(1.12,.26,-.1),.03),SILVER);T(cyY(p-vec3(1.12,.20,-.1),.08,.07),DARK);
  float k=K;K=k*.2;vec3 d=(p-vec3(-.15,.68,-.1))/.2;d.xy=rot(.4)*d.xy;dishy(d);K=k;
}
void man(vec3 p,float suit){ // feet at nought, one unit tall
  vec3 q=vec3(abs(p.x),p.yz);T(sdTaper(q,vec3(.07,.05,0),vec3(.06,.46,0),.050,.065),suit);T(smin(sdEll(p-vec3(0,.62,0),vec3(.135,.20,.09)),sdTaper(q,vec3(.13,.74,0),vec3(.19,.44,.03),.052,.04),.03),suit);T(length((p-vec3(0,.92,0))*vec3(1.1,1.,1.05))-.083,SKIN);T(length((p-vec3(0,.945,-.02))*vec3(1.05,1.,1.))-.085,BLACK);
}
void astro(vec3 p){ // floats, about two units tall
  vec3 q=vec3(abs(p.x),p.yz);T(length((p-vec3(0,.72,0))*vec3(1.,1.,1.))-.28,WHITE);T(sdEll(p-vec3(0,.72,.11),vec3(.215,.185,.20)),VISOR);
  T(sdEll(p-vec3(0,.18,0),vec3(.33,.42,.25))*.9,WHITE);T(bx(p-vec3(0,.24,-.30),vec3(.27,.36,.13),.06),WHITE);T(bx(p-vec3(0,.22,.24),vec3(.14,.09,.05),.02),DARK);
  T(smin(sdTaper(p,vec3(.28,.40,0),vec3(.62,.26,.10),.125,.10),sdTaper(p,vec3(.62,.26,.10),vec3(.88,.62,.25),.10,.085),.05),WHITE);T(smin(sdTaper(p,vec3(-.28,.40,0),vec3(-.60,.12,.10),.125,.10),sdTaper(p,vec3(-.60,.12,.10),vec3(-.62,-.22,.34),.10,.085),.05),WHITE);
  T(smin(sdTaper(p,vec3(.15,-.15,0),vec3(.24,-.62,.12),.15,.12),sdTaper(p,vec3(.24,-.62,.12),vec3(.26,-1.02,-.12),.12,.11),.06),WHITE);T(smin(sdTaper(p,vec3(-.15,-.15,0),vec3(-.20,-.58,.20),.15,.12),sdTaper(p,vec3(-.20,-.58,.20),vec3(-.24,-1.0,.02),.12,.11),.06),WHITE);
  T(cyX(vec3(q.x-.45,p.y-.30,p.z-.05),.128,.025),ORANGE);
}
void module(vec3 p,float l){T(cyX(p,.26,l)-.02,WHITE);T(cyX(vec3(abs(p.x)-l,p.yz),.29,.03),DARK);T(cyX(p,.284,.02),SILVER);T(length(p-vec3(l*.5,.0,.27))-.05,WARM);T(length(p-vec3(-l*.4,.0,.27))-.05,WARM);}
void station(vec3 p){
  module(p,.62);module(p.yxz-vec3(.55,0,0),.30);module(p.zyx-vec3(.62,0,0),.30);
  T(bx(p-vec3(0,.98,0),vec3(1.75,.045,.045),.01),SILVER);vec3 q=vec3(abs(p.x)-1.30,abs(p.y-.98)-.44,p.z);panel(vec3(abs(q.x)-.20,q.yz),vec2(.16,.38));
}
void shuttle(vec3 p){ // nose to the right
  T(sdCap(p*vec3(1,1.,.95),vec3(-.95,0,0),vec3(.75,0,0),.24),WHITE);T(sdEll(p-vec3(.85,-.03,0),vec3(.48,.21,.22)),WHITE);T(sdEll(p-vec3(.98,.10,0),vec3(.17,.09,.17)),BLACK);
  vec3 q=vec3(p.xy,abs(p.z));T(max(max(abs(p.y+.17)-.03,(q.z-.95+.75*sat(p.x+.9)*1.0)*.7),max(-p.x-1.10,p.x-.55)),WHITE);T(max(max(abs(p.y+.205)-.012,(q.z-.95+.75*sat(p.x+.9)*1.0)*.7),max(-p.x-1.12,p.x-.55)),BLACK);
  vec2 w=p.xy-vec2(-1.05,.2);T(max(max(abs(p.z)-.03,(w.x-.45+.6*w.y)*.8),max(-w.x+.35*w.y-.1,max(-w.y,w.y-.62)))*.9,WHITE);
  for(int i=0;i<3;i++){float a=float(i)*TAU/3.+1.57;T(cone((p-vec3(-1.22,sin(a)*.11,cos(a)*.11)).yxz,.10,.05,.08),DARK);}T(cyX(vec3(p.x+1.02,p.y-.17,q.z-.18),.09,.18),WHITE);
}
void spacescope(vec3 p){ // a telescope in orbit, looks right
  T(max(cyX(p,.36,.95),-cyX(p-vec3(.4,0,0),.31,.7)),SILVER);T(cyX(p+vec3(.55,0,0),.42,.38),WHITE);T(cyX(p+vec3(.12,0,0),.43,.04),DARK);T(cyX(p-vec3(.05,0,0),.30,.03),GLASS);
  vec3 q=p-vec3(1.05,.36,0);q.xy=rot(-.75)*q.xy;T(bx(q-vec3(.0,.30,0),vec3(.02,.34,.33),.01),SILVER);
  vec3 s=vec3(p.xy,abs(p.z)-.92);T(bx(s-vec3(-.1,0,0),vec3(.62,.012,.36),.005),CELL);T(sdCap(s,vec3(-.1,0,-.6),vec3(-.1,0,-.3),.025),DARK);
}
float hexd(vec2 p){p=abs(p);return max(p.x*.866+p.y*.5,p.y);}
void honey(vec3 p,float r,float g){ // mirrors like a honeycomb, look at us
  for(int i=0;i<19;i++){vec2 c;if(i==0)c=vec2(0);else if(i<7){float a=float(i)*TAU/6.;c=vec2(cos(a),sin(a));}else{float a=float(i-7)*TAU/12.;c=vec2(cos(a),sin(a))*(i%2==1?2.:1.732);}if(i==0&&g>.5)continue;vec2 o=c*r*.94;vec3 q=p-vec3(o,.10*dot(o,o));vec2 h=q.xy;T(max(hexd(h.yx)-r*.45,abs(q.z)-.02),GOLD);}
  for(int i=0;i<3;i++){float a=float(i)*TAU/3.+PI*.5;T(sdCap(p,vec3(cos(a)*r*1.9,sin(a)*r*1.9,.05),vec3(0,0,1.1),.018),DARK);}T(cyZ(p-vec3(0,0,1.1),.12,.03),DARK);
}
void webb(vec3 p){vec3 q=p;honey(q,.36,1.);for(int i=0;i<3;i++){vec3 s=p-vec3(0,-.82-.07*float(i),-.1);s.xz=rot(.0)*s.xz;T((max(abs(s.x)*.55+abs(s.z)*.9,abs(s.y)*1.)-.0>9.?1.:max(abs(s.x)*.52+abs(s.z)*.85-.95,abs(s.y+.05*abs(s.x))-.010))*.7,i==0?PINK+100.:SILVER);}T(sdCap(p,vec3(0,-.85,-.1),vec3(0,-.3,-.15),.07),DARK);}
void sail(vec3 p){vec3 q=p;float w=.05*(p.x*p.x+p.y*p.y);T(max(abs(q.z-w)-.008,(abs(p.x)+abs(p.y)-1.35)*.7)*.8,max(abs(abs(p.x)-abs(p.y)),0.)<1e-4?DARK:SILVER);T(sdCap(p,vec3(-1.35,0,.10),vec3(1.35,0,.10),.014),DARK);T(sdCap(p,vec3(0,-1.35,.10),vec3(0,1.35,.10),.014),DARK);T(bx(p-vec3(0,0,.18),vec3(.13),.03),FOIL);}
void rock(vec3 p,float s){float d=length(p*vec3(1.,1.25,1.1))-.85;if(d<.5){d+=.30*fbm(p*1.1+s,4);vec3 q=p*2.1+s;vec3 i=floor(q);for(int k=0;k<8;k++){vec3 c=i+vec3(k&1,(k>>1)&1,(k>>2)&1);vec3 h=h33(c+7.);float r=.16+.32*h.x;float e=length(q-c-(h-.5)*.5)-r;d=smax(d,-e*.45,.08);}}T(d*.62,ROCK);}
void ionship(vec3 p){T(bx(p,vec3(.42,.24,.24),.04),FOIL);T(cone((p+vec3(.52,0,0)).yxz,.17,.13,.09),DARK);vec3 q=vec3(p.xy,abs(p.z)-1.05);T(bx(q,vec3(.24,.012,.72),.005),CELL);float k=K;K=k*.4;vec3 d=(p-vec3(.45,.05,0))/.4;d.xy=rot(-1.4)*d.xy;dishy(d);K=k;}
void nuke(vec3 p){ // a long ship between the stars, nose to the right
  T(cyX(p,.045,1.55),SILVER);T(bx(vec3(mod(p.x+.1,.2)-.1,p.yz),vec3(.012,.10,.10),.004)+max(0.,abs(p.x)-1.4),SILVER);T(sdEll(p-vec3(1.5,0,0),vec3(.42,.22,.22)),WHITE);T(sdTorus((p-vec3(.75,0,0)).yxz,vec2(.55,.075)),WHITE);T(max(abs(p.x-.75)-.03,min(abs(p.y),abs(p.z))-.03)+max(0.,length(p.yz)-.55),SILVER);
  float a=atan(p.z,p.y),r=length(p.yz);float s=(fract(a/TAU*5.)-.5)*TAU/5.*r;T(length(vec3(p.x+.55,r-.24,s))-.20,FOIL);T(cone((p+vec3(1.55,0,0)).yxz,.36,.10,.20),DARK);T(cyX(p+vec3(1.15,0,0),.17,.16),DARK);
}
// ---- of the species
void halo(vec3 p){ // rings within rings around a light
  for(int i=0;i<3;i++){float f=float(i);vec3 q=p;q.yz=rot(.5+f*1.05)*q.yz;q.xy=rot(.35*f)*q.xy;float R=1.25-.32*f,r=length(q.xz),a=atan(q.z,q.x);T(length(max(abs(vec2(r-R,q.y))-vec2(.02,.055),0.))-.018,GOLD);float s=(fract(a/TAU*16.)-.5)*TAU/16.*R;T(length(vec3(r-R-.03,q.y,s))-.03,CYAN);}T(length(p)-.13,LIGHT);
}
void city(vec3 p){ // the ark: a dark hull with a town on its back
  float t=p.x/2.2;float s=sqrt(max(1.-t*t,.02));T((length(vec2(p.y*1.5+.25,p.z))-.52*s)*.6+max(0.,abs(p.x)-2.2),DARK);T(max(length(vec3(p.x+.3,p.y+.18,p.z-.45))-.20,-9.),GREEN);
  float c=.17;vec2 i=floor(p.xz/c),f=p.xz-(i+.5)*c;vec3 h=h33(vec3(i,4.));float H=(.12+.62*h.x*h.x)*s;T(max(max(max(abs(f.x),abs(f.y))-.055,p.y-H),max(-p.y-.2,max(abs(p.z)-.36*s,abs(p.x)-1.9)))*.7,CITY);
}
// ---- on the ground
float hill(vec2 x,float f){return fbm(vec3(x*f,2.),5);}
void land(vec3 p,float y,float h,float f,float i){float d=p.y-y;if(d<h+.4)d-=h*hill(p.xz,f);T(d*.7,i);}
void crater(vec3 p,float y){float d=p.y-y-.07*hill(p.xz,1.3);if(d<.6){for(int k=0;k<2;k++){float s=k==0?.7:1.9;vec2 q=p.xz*s+3.;vec2 i=floor(q);vec3 h=h33(vec3(i,float(k)));vec2 f=q-i-.5-(h.xy-.5)*.4;float r=.12+.24*h.z,l=length(f)/r;d-=(.35*r*(smoothstep(1.7,1.,l)-1.8*smoothstep(1.05,.2,l)))/s*.8;}}T(d*.7,STONE);}
void mounts(vec3 p,float z,float h,float s,float i){float d=p.y+1.2;if(p.z<z+2.5){float e=smoothstep(z+2.,z-.8,p.z);d=p.y+1.2-e*h*ridge(vec3(p.x*.33+s,p.z*.3,s),5);d*=.5;}else d=min(d,p.z-z-2.2);T(d,i);}
void sea(vec3 p,float y){T((p.y-y-.02*noise(vec3(p.xz*vec2(2.,5.),1.))-.01*noise(vec3(p.xz*vec2(5.,11.),4.)))*.8,WATER);}
void tree(vec3 p){float r=length(p.xz),a=atan(p.z,p.x);float d=1e5;for(int i=0;i<4;i++){float y=.35+.26*float(i),w=.40-.085*float(i);d=min(d,max(r-w*sat((y+.38-p.y)/.42)*(1.+.12*sin(a*9.)),max(y-p.y,p.y-y-.40)));}T(d*.6,LEAF);T(cyY(p-vec3(0,.2,0),.045,.2),WOOD);}
void woods(vec3 p,float y,float z){ // rows of firs behind z
  if(p.z>z+.6){D=min(D,p.z-z-.2);return;}vec2 c=vec2(.55,.6);vec2 i=floor(p.xz/c);vec3 h=h33(vec3(i,9.));if(float(i.y+1.)*c.y>z)h.x=2.;vec3 q=vec3(p.x-(i.x+.5)*c.x-(h.y-.5)*.12,p.y-y,p.z-(i.y+.5)*c.y-(h.z-.5)*.12);if(h.x<1.){float k=K,s=.62+.55*h.x;K=k*s*.9;tree(q/s);K=k;}D=min(D,.30-max(abs(q.x),abs(q.z))+.12);
}
void tele(vec3 p,float lean,float turn){ // a radio telescope, stands on nought, two units tall
  T(cone(p-vec3(0,.32,0),.34,.17,.32),WHITE);T(cyY(p-vec3(0,.68,0),.24,.06),DARK);p.xz=rot(turn)*p.xz;T(bx(vec3(abs(p.x)-.20,p.y-.86,p.z),vec3(.04,.20,.10),.02),WHITE);
  vec3 q=p-vec3(0,1.05,0);q.yz=rot(lean)*q.yz;T(cone(q+vec3(0,-.05,0),.16,.55,.12),SILVER);dishy(q-vec3(0,.14,0));
}
void dome(vec3 p,float turn,float open){ // an observatory, stands on nought
  T(cyY(p-vec3(0,.30,0),.80,.30),WHITE);T(cyY(p-vec3(0,.60,0),.85,.03),DARK);p.xz=rot(turn)*p.xz;vec3 q=p-vec3(0,.62,0);float s=max(abs(length(q)-.80)-.02,-q.y);float slit=max(abs(q.x)-.15*open,max(-q.z,.05-q.y));T(max(s,-slit),SILVER);
  if(open>.1){vec3 t=q-vec3(0,.12,0);t.yz=rot(.85)*t.yz;T(cyY(t-vec3(0,.38,0),.11,.42),DARK);T(max(length(q)-.62,-slit-.0)+.0,DARK);}T(bx(p-vec3(0,.22,.80),vec3(.11,.20,.03),.01),WARM);
}
void house(vec3 p,vec3 b,float roof){T(bx(p-vec3(0,b.y,0),b,.01),roof>0.?PAPER:CITY);if(roof>0.)T(max(dot(vec2(abs(p.x),p.y-b.y*2.),vec2(.6,.8))-b.x*.62,max(b.y*2.-p.y,abs(p.z)-b.z-.05))*.9,ORANGE);}
void block(vec3 p,vec3 b){T(bx(p-vec3(0,b.y,0),b,.015),CITY);}
void townx(vec3 p,float z,float h){ // a town far away
  if(p.z>z+.3){D=min(D,p.z-z);return;}float c=.5;vec2 i=floor(p.xz/c);vec3 r=h33(vec3(i,3.));if((i.y+1.)*c>z)r.x=0.;vec3 q=vec3(p.x-(i.x+.5)*c,p.y+1.,p.z-(i.y+.5)*c);float H=h*(.15+r.x*r.x);T(max(max(abs(q.x),abs(q.z))-.12-.08*r.y,q.y-H)*.9,CITY);D=min(D,.26-max(abs(q.x),abs(q.z))+.10);
}
void pad(vec3 p){T(bx(p-vec3(-.75,1.35,0),vec3(.17,1.55,.17),.01)+.0,DARK);for(int i=0;i<3;i++)T(bx(p-vec3(-.45,.75+.75*float(i),0),vec3(.2,.03,.06),.01),ORANGE);T(cyY(p-vec3(-.75,3.0,0),.02,.3),SILVER);T(length(p-vec3(-.75,3.3,0))-.05,RED);T(bx(p+vec3(0,.05,0),vec3(1.2,.09,.7),.02),STONE);}
void columns(vec3 p){ // the hall of an old university, stands on nought
  for(int i=0;i<3;i++)T(bx(p-vec3(0,.05+.09*float(i),.1),vec3(1.75-.07*float(i),.05,.9-.1*float(i)),.01),STONE);vec3 q=vec3(abs(p.x),p.yz);float x=clamp(round((p.x-.21)/.42),-4.,3.)*.42+.21;vec3 c=vec3(p.x-x,p.y-.85,p.z-.55);float a=atan(c.z,c.x);T(cyY(c,.095-.008*abs(sin(a*7.)),.58),STONE);T(bx(c-vec3(0,.57,0),vec3(.13,.03,.13),.01),STONE);
  T(bx(p-vec3(0,1.52,.1),vec3(1.65,.09,.6),.02),STONE);T(max(dot(vec2(q.x,p.y-1.6),vec2(.32,.947))-.52,max(1.6-p.y,abs(p.z-.1)-.6)),STONE);T(bx(p-vec3(0,.85,-.2),vec3(1.55,.62,.25),.01),STONE);x=clamp(round(p.x/.42),-3.,3.)*.42;T(bx(p-vec3(x,.85,.06),vec3(.085,.30,.012),.004),WARM);
}
// ---- indoors
void table(vec3 p,float i){T(bx(p-vec3(0,-1.1,0),vec3(6.,.1,2.2),.02),i);}
void screen(vec3 p,vec2 b){T(bx(p,vec3(b+.05,.03),.02),BLACK);T(bx(p-vec3(0,0,.025),vec3(b,.012),.004),SCREEN);}
void monitor(vec3 p){screen(p,vec2(.72,.42));T(cyY(p-vec3(0,-.62,-.04),.05,.18),DARK);T(bx(p-vec3(0,-.80,0),vec3(.28,.02,.18),.01),DARK);}
void rack(vec3 p){T(bx(p,vec3(.42,1.2,.4),.02),BLACK);float y=clamp(round(p.y/.15),-7.,7.)*.15;T(bx(p-vec3(0,y,.40),vec3(.37,.055,.02),.01),DARK);float x=clamp(round((p.x)/.07),-4.,4.)*.07;float h=h21(vec2(x*31.+4.,y*17.+9.));if(h<.6)T(length(p-vec3(x,y+.01,.425))-.016,h<.2?GREEN:h<.4?CYAN:WARM);}
void racks(vec3 p){p.z-=0.;float x=clamp(round(p.x/.95),-4.,4.)*.95;rack(vec3(p.x-x,p.yz));}
void coin(vec3 p){T(cyY(p,.30,.03)-.012,GOLD);T(abs(length(p.xz)-.24)-.012+max(0.,abs(p.y)-.05),GOLD);}
void coins(vec3 p,int n){for(int i=0;i<n;i++){vec3 h=h33(vec3(i,3.,1.));coin(p-vec3((h.x-.5)*.07,.045+.085*float(i),(h.z-.5)*.07));}}
void sheetp(vec3 p,vec2 b){T(bx(p,vec3(b.x,.008,b.y),.004),PAPER);float z=clamp(round(p.z/.09),-floor(b.y/.09-1.),floor(b.y/.09-1.))*.09;T(bx(p-vec3(-.03,.010,z),vec3(b.x*.75,.003,.012),.001),DARK);}
void book(vec3 p,float i){T(bx(p,vec3(.45,.10,.32),.02),i);T(bx(p-vec3(.03,0,0),vec3(.44,.075,.33),.01),PAPER);}
void bulb(vec3 p){T(length(p-vec3(0,.25,0))-.36,YELLOW);T(cone(p+vec3(0,.12,0),.14,.24,.12),YELLOW);T(cyY(p+vec3(0,.32,0),.15,.11)+.012*sin(p.y*70.),SILVER);T(length(p+vec3(0,.43,0))-.08,DARK);}
void mic(vec3 p){T(sdEll(p-vec3(0,.35,0),vec3(.13,.19,.13))+.004*sin(p.y*90.)*sin(atan(p.z,p.x)*14.),SILVER);T(cyY(p-vec3(0,.12,0),.07,.12),BLACK);T(sdCap(p,vec3(0,0,0),vec3(.0,-.7,-.12),.025),DARK);}
void flask(vec3 p,float i){T(max(cone(p,.42,.10,.40),-(p.y+.42)),GLASS);T(cone(p+vec3(0,.16,0),.425,.262,.24),i);T(cyY(p-vec3(0,.52,0),.085,.16),GLASS);T(sdTorus(p-vec3(0,.68,0),vec2(.09,.02)),GLASS);}
void helix(vec3 p){float a=p.y*3.2;vec2 e=vec2(cos(a),sin(a));for(int i=0;i<2;i++){float s=float(i)*2.-1.;T((length(p.xz-e*.36*s)-.065)*.6+max(0.,abs(p.y)-1.5),i==0?CYAN:PINK);}float y=round(p.y/.19)*.19;e=vec2(cos(y*3.2),sin(y*3.2));T(sdCap(p-vec3(0,y,0),vec3(e.x*.36,0,e.y*.36),vec3(-e.x*.36,0,-e.y*.36),.028),SILVER);}
void scope(vec3 p){ // a microscope, stands on nought
  T(bx(p-vec3(0,.05,0),vec3(.42,.05,.30),.03),DARK);T(sdCap(p,vec3(-.28,.1,0),vec3(-.34,.75,0),.07),WHITE);T(sdCap(p,vec3(-.34,.75,0),vec3(-.05,1.12,0),.07),WHITE);T(bx(p-vec3(.05,.42,0),vec3(.28,.025,.20),.01),DARK);vec3 q=p-vec3(.06,1.0,0);q.xy=rot(-.25)*q.xy;T(cyY(q,.085,.34),WHITE);T(cyY(q-vec3(0,.38,0),.06,.10),BLACK);T(cyY(q+vec3(0,.42,0),.045,.09),SILVER);T(cyY(p-vec3(.05,.30,0),.07,.04),YELLOW);
}
void globe(vec3 p,float i){T(length(p-vec3(0,.2,0))-.52,i);vec3 q=p-vec3(0,.2,0);q.xy=rot(.4)*q.xy;T(max(abs(length(q.xy)-.60)-.02,max(abs(q.z)-.02,-q.x-.05)),GOLD);T(cyY(p+vec3(0,.62,0),.05,.2),GOLD);T(cyY(p+vec3(0,.82,0),.30,.03),WOOD);}
void chip(vec3 p){T(bx(p,vec3(.62,.05,.62),.02),BLACK);T(bx(p-vec3(0,.05,0),vec3(.36,.02,.36),.01),SILVER);vec3 q=vec3(abs(p.x),p.y,abs(p.z));if(q.z>q.x)q=q.zyx;float z=clamp(round(q.z/.1),0.,5.)*.1;T(bx(q-vec3(.70,-.02,z),vec3(.10,.012,.025),.005),GOLD);}
void quantum(vec3 p){ // a golden chandelier
  for(int i=0;i<5;i++){float f=float(i);T(cyY(p-vec3(0,1.1-f*.48,0),.66-.10*f,.03),GOLD);float a=atan(p.z,p.x),r=.52-.10*f;a=(fract(a/TAU*7.+.5*f)-.5)*TAU/7.;if(i<4){T(max(length(vec2(length(p.xz)*cos(a)-r,length(p.xz)*sin(a)))-.020,abs(p.y-.86+f*.48)-.24),GOLD);T((length(vec2(length(vec2(length(p.xz)*cos(a)-r*.6,length(p.xz)*sin(a)))-.07,sin(p.y*55.)*.02))-.012)*.6+max(0.,abs(p.y-.86+f*.48)-.16),SILVER);}}T(cyY(p+vec3(0,1.08,0),.16,.14),SILVER);
}
void ringm(vec3 p,float n,float i){ // magnets on a ring that lies flat
  float a=atan(p.z,p.x),r=length(p.xz);T(length(vec2(r-1.,p.y))-.05,SILVER);float s=(fract(a/TAU*n)-.5)*TAU/n;T(bx(vec3(r*cos(s)-1.,p.y,r*sin(s)),vec3(.13,.13,2.2/n),.03),i);
}
void detect(vec3 p){ // a detector as big as a cathedral, looks at us
  float r=length(p.xy),a=atan(p.y,p.x);for(int i=0;i<4;i++){float f=float(i);float R=1.55-.36*f;float t=(fract(a/TAU*(16.-2.*f)+.25*f)-.5)*TAU/(16.-2.*f);T(max(max(abs(r-R)-.13,abs(p.z+.25*f)-.25),-(abs(t*r)-.035)*1.)*.9,i==0?ORANGE:i==1?SILVER:i==2?FOIL:DARK);}T(cyZ(p,.30,.5),DARK);T(cyZ(p,.09,.9),GOLD);
}
void heli(vec3 p){T(bx(p,vec3(.16,.15,.15),.04),FOIL);T(cyY(p-vec3(0,.35,0),.022,.32),DARK);for(int i=0;i<2;i++){vec3 q=p-vec3(0,.42+.20*float(i),0);q.xz=rot(.35+1.3*float(i))*q.xz;T(bx(q,vec3(1.15,.012,.075-.02*abs(q.x)),.005),BLACK);}T(bx(p-vec3(0,.76,0),vec3(.20,.012,.14),.005),CELL);vec3 q=vec3(abs(p.x),p.y,abs(p.z));T(sdCap(q,vec3(.10,-.05,.10),vec3(.36,-.55,.36),.016),SILVER);}
void drone(vec3 p){T(bx(p,vec3(.62,.12,.26),.06),WHITE);T(bx(p-vec3(-.62,.16,0),vec3(.12,.16,.12),.04),DARK);vec3 q=vec3(abs(p.x)-.62,p.y,abs(p.z)-.62);T(sdCap(q,vec3(-.3,.0,-.4),vec3(0,.16,0),.03),DARK);for(int i=0;i<2;i++){vec3 r=q-vec3(0,.20-.16*float(i)*2.,0);r.xz=rot(.6+float(i)*1.2+p.x)*r.xz;T(bx(r,vec3(.48,.010,.045),.004),BLACK);}T(cyY(q-vec3(0,.05,0),.05,.17),DARK);T(sdCap(vec3(p.x,p.y,abs(p.z)),vec3(-.5,-.42,.32),vec3(.5,-.42,.32),.025),SILVER);T(sdCap(vec3(abs(p.x),p.y,abs(p.z)),vec3(.3,-.1,.2),vec3(.35,-.42,.32),.02),SILVER);}
void tardi(vec3 p){ // a water bear
  float d=sdEll(p,vec3(.92,.47,.44));d+=.05*pow(abs(cos(p.x*6.8)),8.);d=smin(d,length((p-vec3(.92,-.02,0))*vec3(.9,1.,1.))-.27,.07);d=smin(d,cyX(p-vec3(1.24,-.06,0),.10,.08)-.03,.05);d=smax(d,-(length(p-vec3(1.38,-.06,0))-.085),.03);
  vec3 q=vec3(p.xy,abs(p.z));for(int i=0;i<4;i++){float x=-.72+.44*float(i);d=smin(d,sdTaper(q,vec3(x,-.25,.26),vec3(x+.08,-.55,.42),.16,.10),.07);for(int k=0;k<3;k++)T(sdTaper(q,vec3(x+.05+.05*float(k),-.62,.44),vec3(x+.08+.07*float(k),-.74,.52),.020,.004),DARK);}
  T(d*.7,SKIN);T(length(q-vec3(1.06,.10,.19))-.045,BLACK);
}
void egg(vec3 p,float i){float r=length(p.xz);T((length(vec3(p.x,p.y*(p.y>0.?.68:.88),p.z))-.52)*.8+.012*fbm(p*5.,3),i);}
void capsule(vec3 p){T(max(cone(p,.62,.24,.42),-1.),WHITE);T(sdEll(p+vec3(0,.42,0),vec3(.64,.16,.64)),WOOD);T(cyY(p-vec3(0,.45,0),.20,.05),DARK);T(length(p-vec3(.16,.08,.38))-.10,GLASS);}
void chute(vec3 p){float r=length(p.xz),a=atan(p.z,p.x);float d=max(abs(length(p*vec3(1.,1.25,1.))-1.)-.015,-p.y);d+=.03*abs(sin(a*6.));T(d*.8,fract(a/TAU*6.)<.5?ORANGE:WHITE);for(int i=0;i<6;i++){float b=float(i)*TAU/6.;T(sdCap(p,vec3(cos(b)*.98,0,sin(b)*.98),vec3(0,-1.5,0),.008),DARK);}}
void stele(vec3 p,int k,float i){ // a tablet with a sign
  float b=max(bx(p,vec3(.42,.80,.13),.05),length(vec2(p.x,max(p.y-.40,0.)))-.42)+.03*fbm(p*4.+float(k),4);vec2 g=p.xy/.27;float d;
  if(k==0)d=length(g)-.62;else if(k==1)d=max(length(g)-.66,.56-length(g-vec2(.30,.12)));else if(k==2)d=min(abs(g.y-.24-.17*sin(g.x*5.2)),abs(g.y+.24-.17*sin(g.x*5.2)))-.085+max(0.,abs(g.x)-.72);else if(k==3)d=length(g)-.50-.17*cos(atan(g.y,g.x)*6.);else if(k==4)d=max(abs(g.x)*.866+(g.y+.12)*.5,-g.y-.12)-.40;else if(k==5)d=min(max(abs(g.x)-.16,abs(g.y)-.68),max(abs(g.y)-.16,abs(g.x)-.68));else d=min(abs(length(g)-.52)-.10,length(g)-.20);
  d*=.27;T(max(b,-max(d,.06-p.z))*.85,STONE);T(max(b+.035,d)*.85,i);
}
void truss(vec3 p,float l,float w){vec3 q=vec3(p.x,abs(p.yz)-w);T(max(length(q.yz)-.022,abs(p.x)-l),SILVER);float x=mod(p.x,w*2.)-w;T(max(min(abs(abs(x)-abs(p.y))*.7+max(0.,abs(abs(p.z)-w)),abs(abs(x)-abs(p.z))*.7+max(0.,abs(abs(p.y)-w)))-.014,max(abs(p.x)-l,max(abs(p.y),abs(p.z))-w-.02))*.7,SILVER);}
// ---- painted straight on the sky
vec3 space(vec3 rd,vec3 a,vec3 b){return stars(rd,1.1)+nebula(rd,a,b,3.7)*.9;}
vec3 night(vec2 u,vec3 rd,vec3 glow,float hz){vec3 c=stars(rd,1.2);vec2 q=rot(.5)*(u-vec2(.2,.1));float w=fbm(vec3(q*3.,2.),6);float m=exp(-pow((q.y+.10*w)/.17,2.));c+=vec3(.20,.24,.42)*m*(.35+.8*sat(.5+w))*(1.-.8*smoothstep(.0,.35,fbm(vec3(q*5.,7.),5))*exp(-pow(q.y/.07,2.)));c+=vec3(.012,.022,.060);return c+glow*exp(-max(u.y-hz,0.)*6.);}
#define SPB space(rd,vec3(.03,.09,.34),vec3(.08,.05,.28))
#define SPV space(rd,vec3(.10,.05,.34),vec3(.26,.05,.30))
#define SPR space(rd,vec3(.24,.08,.03),vec3(.20,.04,.16))
#define SPG space(rd,vec3(.02,.20,.20),vec3(.03,.08,.28))
#define SPK (stars(rd,1.)+vec3(.004,.006,.014))
#define NT(g) night(u,rd,g,-.2)
vec3 day(vec2 u,vec3 top,vec3 low,float hz){vec3 c=mix(low,top,smoothstep(hz,hz+.75,u.y));float w=fbm(vec3(u*vec2(2.2,5.),1.),6);return c+low*.35*smoothstep(.05,.5,w);}
vec3 room(vec2 u,vec3 a){float l=length(u*vec2(.6,1.));return a*(.16+.5*exp(-l*l*3.5));}
vec3 tex(int k,vec3 n){
  if(k==1){float a=fbm(n*3.,6),b=ridge(n*4.,5);return vec3(.40,.35,.31)*(.7+.8*a+.35*b);}
  if(k==2){float a=fbm(n*vec3(1.2,4.,1.2)+fbm(n*2.,4),6);return mix(vec3(.80,.55,.25),vec3(1.,.86,.58),sat(.5+a));}
  if(k==3){float a=fbm(n*1.7+1.3,7);vec3 c=mix(vec3(.02,.09,.30),mix(vec3(.10,.26,.08),vec3(.42,.34,.18),sat(.5+2.*noise(n*3.))),smoothstep(.02,.08,a));float w=fbm(n*vec3(2.,3.2,2.)+fbm(n*3.+5.,4)*1.2+8.,6);c=mix(c,vec3(.95),smoothstep(.02,.40,w)*.9);return mix(c,vec3(.95),smoothstep(.86,.93,abs(n.y)));}
  if(k==4){float a=fbm(n*2.+4.,7);vec3 c=mix(vec3(.62,.25,.10),vec3(.28,.11,.06),smoothstep(-.05,.35,a));c*=1.+.35*fbm(n*9.,4);return mix(c,vec3(.92,.88,.85),smoothstep(.90,.94,n.y+.05*a));}
  if(k==5){float t=fbm(n*vec3(2.,9.,2.),5);float b=sin(n.y*16.+t*2.2);vec3 c=mix(vec3(.58,.34,.20),vec3(.92,.80,.64),sat(.5+.55*b));vec2 s=(n.xy-vec2(.25,-.32))/vec2(.24,.11);float g=length(s+.25*t);c=mix(c,vec3(.68,.20,.09),smoothstep(1.1,.7,g)*step(0.,n.z));return c*(1.+.25*t);}
  if(k==6){float b=sin(n.y*20.+fbm(n*3.,4));return mix(vec3(.72,.57,.36),vec3(.95,.84,.60),sat(.5+.4*b));}
  if(k==7)return vec3(.42,.78,.84)*(1.+.10*sin(n.y*7.)+.08*fbm(n*2.,4));
  if(k==8){float a=fbm(n*vec3(1.5,6.,1.5),6);return mix(vec3(.07,.18,.70),vec3(.30,.50,1.),sat(.4+a))+vec3(.5)*smoothstep(.25,.5,fbm(n*vec3(2.,12.,2.)+4.,5));}
  if(k==9){float a=fbm(n*1.6+2.,6),b=fbm(n*8.,5);return vec3(.52,.51,.49)*(.78-.55*smoothstep(.0,.25,a)+.45*b);}
  if(k==10){float a=ridge(n*2.2,6);return mix(vec3(.80,.86,.92),vec3(.42,.28,.22),smoothstep(.72,.95,a))*(1.+.2*fbm(n*4.,4));}
  if(k==11){float a=ridge(n*2.,6);return vec3(.10,.07,.07)*(1.+fbm(n*4.,4));}
  float a=fbm(n*1.6+6.,7);vec3 c=mix(vec3(.02,.20,.24),vec3(.22,.34,.16),smoothstep(.05,.12,a));return mix(c,vec3(.9,.95,.95),smoothstep(.05,.45,fbm(n*vec3(2.,3.,2.)+3.,6)));
}
void pl(inout vec3 c,vec2 u,vec2 o,float r,int k,vec3 l){ // a planet: 1-8 in their order, 9 moon, 10 ice, 11 lava, 12 far seas
  vec2 m=(u-o)/r;float q=length(m);l=normalize(l);vec3 at=k==3?vec3(.25,.5,1.):k==2?vec3(1.,.75,.4):k==4?vec3(.8,.42,.25):k==7?vec3(.4,.9,1.):k==8?vec3(.25,.4,1.):k==12?vec3(.3,.9,.8):k==5||k==6?vec3(.7,.5,.32):vec3(.0);
  bool in_=q<1.;
  if(in_){vec3 n=vec3(m,sqrt(1.-q*q));vec3 w=n;w.xy=rot(.38)*w.xy;vec3 a=tex(k,w);float li=sat(dot(n,l)*1.1+.02);if(k==1||k==9||k==4||k==10){float e=.02;float b=fbm(w*7.,5),b2=fbm(w*7.+l*e*4.,5);li*=1.+2.2*(b-b2);li=max(li,0.);}c=a*(li*2.1+.010)+at*pow(1.-n.z,2.2)*(li*1.3+.02);if(k==11)c+=vec3(1.,.25,.04)*pow(ridge(w*2.,6),9.)*4.;}
  else c+=at*exp(-(q-1.)*16.)*.55*sat(dot(m/q,l.xy)+.45);
  if(k==6||k==7){vec2 v=rot(k==7?1.2:.38)*m;v.y/=.27;float rr=length(v);if(rr>1.22&&rr<2.25&&!(in_&&v.y>0.)){float b=k==7?smoothstep(.03,.0,abs(rr-1.9))*.35:(.55+.45*noise(vec3(rr*16.,1.,1.)))*(1.-.85*smoothstep(.05,.02,abs(rr-1.88)))*smoothstep(1.22,1.34,rr)*smoothstep(2.25,2.18,rr);vec2 sh=m-l.xy*dot(m,l.xy);float s=(length(sh)<1.&&dot(m,l.xy)<0.)?.15:1.;c=mix(c,vec3(.95,.82,.62)*1.5*s,b*.92);}}
}
void sol(inout vec3 c,vec2 u,vec2 o,float r,vec3 h){ // a star close by
  vec2 m=u-o;float q=length(m)/r,a=atan(m.y,m.x);if(q<1.){vec3 n=vec3(m/r,sqrt(1.-q*q));float g=ridge(n*5.,6),f=fbm(n*2.,5);c=h*(1.5+1.6*g*g+1.2*f)*(.5+.9*n.z);}
  float f=fbm(vec3(cos(a)*2.,sin(a)*2.,q*.7),5);c+=h*exp(-max(q-1.,0.)*(4.2-3.*f))*step(1.,q)*1.5+h*.30*exp(-max(q-1.,0.)*.9)*step(1.,q);
}
void sparkle(inout vec3 c,vec2 u,vec2 o,float r,vec3 h){ // a star far away, with rays
  vec2 m=abs(u-o)/r;float l=length(m);c+=h*(.045/(l*l+.004)*exp(-l*1.1)+.9*exp(-m.x*38.-m.y*1.8)+.9*exp(-m.y*38.-m.x*1.8)+.25*exp(-l*2.2));
}
void comet(inout vec3 c,vec2 u,vec2 o,vec2 d,float s){d=normalize(d);vec2 m=(u-o)/s;float x=dot(m,d),y=dot(m,vec2(-d.y,d.x));float n=fbm(vec3(x*1.6,y*9.,3.),5);
  float w=.05+.20*max(x,0.);c+=vec3(.35,.62,1.)*step(-.05,x)*exp(-pow(y/w,2.))*exp(-x*.85)*(.75+1.1*n);float yy=y-.22*x*x*.6;c+=vec3(1.,.82,.55)*step(-.05,x)*exp(-pow(yy/(w*.75),2.))*exp(-x*1.1)*.45*(1.+n);float l=length(m);c+=vec3(.8,1.,.95)*(.012/(l*l+.0035));}
void galaxy(inout vec3 c,vec2 u,vec2 o,float r,float an,float fl,vec3 h){vec2 m=rot(an)*(u-o)/r;m.y/=fl;float l=length(m),a=atan(m.y,m.x);float s=.5+.5*cos(2.*a+7.*log(l+.06)*1.0+1.5*fbm(vec3(m*2.,2.),5));c+=h*exp(-l*2.6)*(.25+1.3*pow(s,1.6))*(1.+fbm(vec3(m*6.,1.),5))+vec3(1.,.85,.6)*exp(-l*l*30.)*1.4+vec3(1.,.45,.6)*.6*smoothstep(.45,.7,fbm(vec3(m*7.,9.),4)+.35*s)*exp(-l*1.8);}
void hole(inout vec3 c,vec2 u,vec2 o,float r){vec2 m=(u-o)/r;float l=length(m),a=atan(m.y,m.x);float n=fbm(vec3(cos(a)*1.5,sin(a)*1.5,l*2.),5);c*=smoothstep(.70,1.0,l);c+=vec3(1.,.42,.10)*exp(-pow((l-1.12)/(.20+.05*n),2.))*(1.5-1.0*m.y)*(1.+.6*n)*1.15+vec3(1.,.75,.4)*exp(-pow((l-1.02)/.05,2.))*(1.1-.7*m.y);}
float hollow(inout vec3 c,vec2 m,float h){ // space sags and opens onto the dark: 2 wide, 2h high
  float x=abs(m.x),e=abs(m.y)-h*pow(max(1.-x*x,0.),1.3)+.45*max(x-1.,0.);
  float n=noise(vec3(m.x*2.2,e*34.,3.)),k=noise(vec3(m.x*5.,e*80.,8.));
  c*=.25+.75*smoothstep(0.,.26,e);
  c+=vec3(.60,.46,.82)*(exp(-max(e,0.)*16.)*(.42+.95*n*n)+exp(-max(e,0.)*7.)*.35*pow(k,4.))*smoothstep(1.35,.55,x);
  c=mix(c,vec3(.004,.002,.010),smoothstep(.012,-.012,e));
  return e;
}
void rift(inout vec3 c,vec2 u,vec2 o,float r){ // the eye that looks out of it
  vec2 m=(u-o)/r;float e=hollow(c,m,.42),l=length(m),a=atan(m.y,m.x),in_=smoothstep(.012,-.02,e);
  float f=noise(vec3(cos(a)*11.,sin(a)*11.,l*5.)),g=noise(vec3(cos(a)*24.,sin(a)*24.,l*4.+7.)),v=.45+.75*f+.55*g;
  vec3 k=mix(vec3(1.,.86,.66)*1.5,vec3(.95,.30,.85),smoothstep(.10,.22,l));k=mix(k,vec3(.34,.10,.85),smoothstep(.20,.38,l));
  c+=vec3(.42,.10,.62)*exp(-max(l-.38,0.)*13.)*.35*in_;
  c=mix(c,k*v*1.55,smoothstep(.43,.30,l+.07*f)*in_);
  float p=length(m*vec2(1./.060,1./.215));
  c+=vec3(1.,.90,.80)*exp(-abs(p-1.)*5.)*.9*in_;
  c*=1.-smoothstep(1.04,.93,p)*in_;
}
void jelly(inout vec3 c,vec2 u,vec2 o,float r,vec3 h){ // the living nebula
  vec2 m=(u-o)/r;m+=.05*vec2(noise(vec3(m*2.,1.)),noise(vec3(m*2.,5.)));float b=length(m*vec2(1.,m.y>0.?1.25:2.6));float n=.5+.8*ridge(vec3(m*2.2,2.),5);c+=h*(smoothstep(1.,.2,b)*.55*n+exp(-pow((b-.97)/.07,2.))*.7*n)+vec3(.35,.55,1.)*exp(-pow((b-1.02)/.05,2.))*.35;
  if(m.y<.05)for(int i=0;i<9;i++){float f=float(i)-4.;float x=f*.19+.10*sin(m.y*3.+f*1.7)*(-m.y);float d=abs(m.x-x*(1.+.12*m.y));c+=mix(h,vec3(.25,.7,1.),h11(f+9.))*exp(-d*d/.0010)*.55*smoothstep(-2.4,-.2,m.y)*smoothstep(.05,-.15,m.y);}
}
// a surface for each of the numbers above
Mat stuff(float i,vec3 p,vec3 n,vec3 tint){
  float w=fbm(p*5.,4);
  if(i==WHITE)return Mat(vec3(.74,.75,.77)*(1.+.12*w)*(1.-.35*smoothstep(.96,1.,cos(p.y*30.))*.3),.45,0.,vec3(0));
  if(i==FOIL){vec3 b=vec3(noise(p*16.),noise(p*16.+5.),noise(p*16.+9.));return Mat(vec3(1.,.63,.22)*(1.+.5*b.x),.28+.18*b.y,1.,vec3(0));}
  if(i==DARK)return Mat(vec3(.13,.135,.15),.42,.6,vec3(0));
  if(i==CELL){vec3 f=abs(fract(p*11.)-.5);float g=step(.45,max(f.x,max(f.y,f.z)));return Mat(mix(vec3(.022,.055,.24),vec3(.35,.38,.45),g*.6),.20,.35,vec3(.01,.025,.09));}
  if(i==SILVER)return Mat(vec3(.72,.74,.78)*(1.+.1*w),.24,1.,vec3(0));
  if(i==ROCK)return Mat(vec3(.27,.245,.225)*(1.+.7*w),.85,0.,vec3(0));
  if(i==WARM)return Mat(vec3(0),.4,0.,vec3(1.,.62,.24)*5.);
  if(i==CYAN)return Mat(vec3(0),.4,0.,vec3(.14,.80,1.)*4.);
  if(i==ORANGE)return Mat(vec3(.85,.24,.06),.42,0.,vec3(0));
  if(i==BLACK)return Mat(vec3(.018,.019,.024),.32,0.,vec3(0));
  if(i==STONE)return Mat(vec3(.40,.395,.385)*(1.+.45*w),.8,0.,vec3(0));
  if(i==ICE)return Mat(vec3(.66,.79,.92)*(1.+.25*w),.22+.2*sat(w+.4),0.,vec3(.010,.03,.06));
  if(i==RED)return Mat(vec3(.60,.045,.035),.4,0.,vec3(.42,.015,.012));
  if(i==WOOD)return Mat(vec3(.34,.17,.075)*(1.+.5*noise(p*vec3(2.,14.,14.))),.5,0.,vec3(0));
  if(i==PAPER)return Mat(vec3(.82,.79,.72),.8,0.,vec3(0));
  if(i==SKIN)return Mat(vec3(.72,.44,.33)*(1.+.2*w),.5,0.,vec3(.02,.008,.006));
  if(i==LEAF)return Mat(vec3(.045,.13,.055)*(1.+w),.8,0.,vec3(0));
  if(i==GLASS)return Mat(vec3(.05,.12,.16),.06,.2,vec3(.012,.05,.07));
  if(i==SAND)return Mat(tint*(1.+.45*w),.9,0.,vec3(0));
  if(i==GOLD)return Mat(vec3(1.,.70,.28),.16+.1*sat(w),1.,vec3(0));
  if(i==FIRE)return Mat(vec3(0),1.,0.,mix(vec3(1.,.36,.06)*9.,vec3(1.,.80,.45)*17.,sat(.5+w)));
  if(i==VISOR)return Mat(vec3(1.,.62,.20),.07,1.,vec3(0));
  if(i==CLOTH)return Mat(vec3(.07,.13,.34),.75,0.,vec3(0));
  if(i==LIGHT)return Mat(vec3(0),.4,0.,vec3(1.,.96,.88)*9.);
  if(i==VIOLET)return Mat(vec3(0),.4,0.,vec3(.62,.22,1.)*6.);
  if(i==SCREEN){vec2 q=p.xy*vec2(1.,3.6);float r=floor(q.y),f=fract(q.y)-.5;float a=.06*noise(vec3(p.x*14.,r,1.))+.38*sin(p.x*23.+r)*exp(-pow((fract(p.x*.45+h11(r+4.))-.5)*7.,2.));float d=abs(f-a)/(1.+6.*abs(a));vec2 g=abs(fract(p.xy*3.6)-.5);return Mat(vec3(.01),.15,0.,vec3(.03,.10,.20)+vec3(.05,.22,.34)*smoothstep(.47,.5,max(g.x,g.y))+mix(vec3(.15,.85,1.),vec3(1.,.62,.2),step(.7,h11(r+9.)))*(exp(-d*d/.0011)*2.6+exp(-d*9.)*.22));}
  if(i==PINK)return Mat(vec3(0),.4,0.,vec3(1.,.22,.52)*5.);
  if(i==PINK+100.)return Mat(vec3(.72,.45,.62),.25,.9,vec3(0));
  if(i==YELLOW)return Mat(vec3(0),.4,0.,vec3(1.,.74,.22)*5.);
  if(i==BLUE)return Mat(vec3(0),.4,0.,vec3(.16,.40,1.)*6.);
  if(i==GREEN)return Mat(vec3(0),.4,0.,vec3(.16,1.,.42)*5.);
  if(i==HIDE)return Mat(vec3(.045,.055,.09)*(1.+w),.30,.2,vec3(0.));
  if(i==EGG){float v=ridge(p*2.6,4);return Mat(mix(vec3(.10,.035,.030),vec3(.34,.15,.09),sat(.5+w)),.24,0.,vec3(1.,.30,.06)*(.05+2.2*pow(v,9.))+vec3(.05,.6,.8)*.18*smoothstep(.2,.5,w));}
  if(i==WATER)return Mat(vec3(.010,.030,.050),.09,0.,vec3(0));
  if(i==CITY){vec2 q=(abs(n.x)>.5?p.zy:p.xy)*vec2(16.,14.);vec3 h=h33(vec3(floor(q),2.));vec2 f=abs(fract(q)-.5);return Mat(vec3(.10,.11,.14),.5,0.,abs(n.y)<.5&&h.x<.42&&max(f.x,f.y)<.32?mix(vec3(1.,.66,.30),vec3(.6,.8,1.),step(.8,h.y))*(1.+3.*h.z):vec3(0));}
  return Mat(tint,.6,0.,vec3(0));
}
