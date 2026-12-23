// Accumulates many samples of a scene in high dynamic range, then adds the glow
// of a lens, a film curve and a little grain.
window.renderScene = async (lib, scene, W, H, SPP) => {
  document.body.innerHTML = "";
  const cv = document.createElement("canvas"); cv.width = W; cv.height = H; document.body.append(cv);
  const gl = cv.getContext("webgl2", { preserveDrawingBuffer: true, antialias: false, powerPreference: "high-performance" });
  if (!gl) throw new Error("no webgl2");
  gl.getExtension("EXT_color_buffer_float"); gl.getExtension("EXT_float_blend"); gl.getExtension("OES_texture_float_linear");
  const dbg = gl.getExtension("WEBGL_debug_renderer_info");
  const name = dbg ? gl.getParameter(dbg.UNMASKED_RENDERER_WEBGL) : "?";
  const VS = `#version 300 es
  void main(){vec2 p=vec2((gl_VertexID<<1)&2,gl_VertexID&2);gl_Position=vec4(p*2.-1.,0.,1.);}`;
  const prog = (fs) => {
    if (gl.isContextLost()) throw new Error("context lost");
    const p = gl.createProgram();
    for (const [t, s] of [[gl.VERTEX_SHADER, VS], [gl.FRAGMENT_SHADER, fs]]) {
      const o = gl.createShader(t); gl.shaderSource(o, s); gl.compileShader(o); gl.attachShader(p, o);
      if (t === gl.FRAGMENT_SHADER && !gl.getShaderParameter(o, gl.COMPILE_STATUS)) throw new Error("GLSL " + gl.getShaderInfoLog(o));
    }
    gl.linkProgram(p);
    if (!gl.getProgramParameter(p, gl.LINK_STATUS)) throw new Error("link " + gl.getProgramInfoLog(p));
    return p;
  };
  const target = (w, h) => {
    const tex = gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA32F, w, h, 0, gl.RGBA, gl.FLOAT, null);
    for (const [k, v] of [[gl.TEXTURE_MIN_FILTER, gl.LINEAR], [gl.TEXTURE_MAG_FILTER, gl.LINEAR], [gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]]) gl.texParameteri(gl.TEXTURE_2D, k, v);
    const fb = gl.createFramebuffer(); gl.bindFramebuffer(gl.FRAMEBUFFER, fb); gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, tex, 0);
    return { tex, fb, w, h };
  };
  const vao = gl.createVertexArray(); gl.bindVertexArray(vao);
  const nap = () => new Promise((r) => setTimeout(r, 0));
  const t0 = performance.now();
  const P = prog(`#version 300 es
  precision highp float; precision highp int;
  out vec4 outColor; uniform vec2 R; uniform float S; uniform float SPP;
  ${lib}
  ${scene}
  void main(){
    seed(gl_FragCoord.xy, S);
    vec2 px = gl_FragCoord.xy + vec2(rnd(), rnd()) - .5;
    vec2 uv = (px - .5*R)/R.y;          // y from -.5 to .5
    vec3 c = shade(uv);
    if (any(isnan(c)) || any(isinf(c))) c = vec3(0);
    outColor = vec4(min(c, vec3(60.)), 1.);
  }`);
  const tc = performance.now() - t0;
  const acc = target(W, H);
  gl.bindFramebuffer(gl.FRAMEBUFFER, acc.fb); gl.viewport(0, 0, W, H); gl.clearColor(0, 0, 0, 0); gl.clear(gl.COLOR_BUFFER_BIT);
  gl.enable(gl.BLEND); gl.blendFunc(gl.ONE, gl.ONE); gl.enable(gl.SCISSOR_TEST);
  gl.useProgram(P); gl.uniform2f(gl.getUniformLocation(P, "R"), W, H); gl.uniform1f(gl.getUniformLocation(P, "SPP"), SPP);
  const uS = gl.getUniformLocation(P, "S"); const one = new Float32Array(4);
  const T = 160; // small tiles, so that the card is never held for long
  for (let s = 0; s < SPP; s++) {
    gl.uniform1f(uS, s);
    for (let y = 0; y < H; y += T) for (let x = 0; x < W; x += T) { gl.scissor(x, y, T, T); gl.drawArrays(gl.TRIANGLES, 0, 3); gl.readPixels(x, y, 1, 1, gl.RGBA, gl.FLOAT, one); }
    await nap();
  }
  gl.disable(gl.SCISSOR_TEST); gl.disable(gl.BLEND);
  // glow
  const quad = (p, src, dst, more = {}) => {
    gl.bindFramebuffer(gl.FRAMEBUFFER, dst ? dst.fb : null); gl.viewport(0, 0, dst ? dst.w : W, dst ? dst.h : H); gl.useProgram(p);
    src.forEach((t, i) => { gl.activeTexture(gl.TEXTURE0 + i); gl.bindTexture(gl.TEXTURE_2D, t.tex); gl.uniform1i(gl.getUniformLocation(p, "T" + i), i); });
    gl.uniform2f(gl.getUniformLocation(p, "px"), 1 / src[0].w, 1 / src[0].h);
    for (const k in more) gl.uniform1f(gl.getUniformLocation(p, k), more[k]);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  };
  const head = `#version 300 es
  precision highp float; out vec4 o; uniform sampler2D T0, T1; uniform vec2 px; uniform float n, k;`;
  const down = prog(`${head} uniform vec2 dstSize; void main(){vec2 u=gl_FragCoord.xy*px*2.;vec4 c=vec4(0);
    for(int i=-2;i<=1;i++)for(int j=-2;j<=1;j++){vec4 q=texture(T0,u+vec2(float(i)+.5,float(j)+.5)*px*1.0);q/=n;q.rgb/=1.+k*max(q.r,max(q.g,q.b));c+=q;}o=vec4(c.rgb/16.,1);}`);
  const up = prog(`${head} void main(){vec2 u=gl_FragCoord.xy*px*.5;vec3 c=vec3(0);float w=0.;
    for(int i=-2;i<=2;i++)for(int j=-2;j<=2;j++){float g=exp(-float(i*i+j*j)*.32);c+=texture(T0,u+vec2(i,j)*px).rgb*g;w+=g;}
    o=vec4(c/w*k+texture(T1,u).rgb,1);}`);
  const levels = []; let src = acc, n = SPP;
  for (let i = 0, w = W >> 1, h = H >> 1; i < 7 && w > 6 && h > 6; i++, w >>= 1, h >>= 1) { const t = target(w, h); quad(down, [src], t, { n, k: i ? 0 : 0.04 }); levels.push(t); src = t; n = 1; }
  let b = levels[levels.length - 1];
  for (let i = levels.length - 2; i >= 0; i--) { const t = target(levels[i].w, levels[i].h); quad(up, [b, levels[i]], t, { k: 1.0 }); b = t; }
  const last = prog(`${head} uniform float bloom, expo, grain, sat, lv, raw; 
    vec3 aces(vec3 x){ // fitted ACES, keeps bright colours from going flat
      const mat3 A=mat3(.59719,.076,.0284,.35458,.90834,.13383,.04823,.01566,.83777);
      const mat3 B=mat3(1.60475,-.10208,-.00327,-.53108,1.10813,-.07276,-.07367,-.00605,1.07602);
      x=A*x; x=(x*(x+.0245786)-.000090537)/(x*(.983729*x+.4329510)+.238081); return clamp(B*x,0.,1.);}
    float h(vec2 p){return fract(sin(dot(p,vec2(12.9898,78.233)))*43758.5453);}
    void main(){vec2 u=gl_FragCoord.xy*px;vec3 c=texture(T0,u).rgb/n;vec3 g=texture(T1,u).rgb/lv; if(raw>.5){o=vec4(c,1);return;}
    c=mix(c,g,bloom); c*=expo; vec2 q=u-.5; c*=1.-dot(q,q)*.55;
    float l=dot(c,vec3(.2126,.7152,.0722)); c=max(vec3(0),mix(vec3(l),c,sat));
    c=aces(c); c=pow(c,vec3(1./2.2)); c+=(h(gl_FragCoord.xy)-.5)*grain; o=vec4(c,1);}`);
  const opt = Object.assign({ bloom: 0.16, expo: 1, grain: 0.012, sat: 1.05, raw: 0 }, JSON.parse((/\/\/@post (.*)/.exec(scene) || [, "{}"])[1]));
  quad(last, [acc, b], null, { n: SPP, lv: levels.length, ...opt });
  gl.finish();
  return `${name} | compile ${(tc / 1000).toFixed(1)}s err ${gl.getError()}`;
};
