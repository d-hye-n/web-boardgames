// 시크릿 히틀러 (Secret Hitler) client UI, tutorial and license wiring.
// Official Secret Hitler artwork & rules by Mike Boxleiter, Tommy Maranges,
// Max Temkin, and Mac Schubert (https://www.secrethitler.com), translated into
// Korean and distributed under CC BY-NC-SA 4.0.
(function () {
  const { $, W, esc, sendAction, newcomers } = window.WBGUtil;

  const ART = "secrethitler/";

  const PHASE_LABEL = {
    nominate: "🏛️ 수상 지명",
    vote: "🗳️ 정부 투표",
    president: "📜 대통령 입법",
    chancellor: "⚖️ 수상 입법",
    veto: "✋ 거부권 결정",
    power: "⚡ 대통령 권한",
    done: "🏁 게임 종료",
  };

  const ROLE_NAME = {
    liberal: "자유주의자",
    fascist: "파시스트",
    hitler: "히틀러",
  };

  const POWER_INFO = {
    investigate: { label: "당적 조사", desc: "한 명의 정당 당원증을 비밀리에 확인합니다. 히틀러도 파시스트로 표시됩니다." },
    special: { label: "특별 선거", desc: "다음 라운드의 대통령 후보를 직접 지목합니다. 이후에는 원래 순서로 돌아갑니다." },
    peek: { label: "법률 보기", desc: "덱 맨 위 법률 3장의 순서를 바꾸지 않고 비밀리에 확인합니다." },
    execute: { label: "처형", desc: "한 명을 처형합니다. 히틀러라면 자유주의 진영이 즉시 승리합니다." },
  };

  // Exact slot & tracker coordinates measured on the 1600px-wide official boards.
  const LIB_TRACKER_X = [34.38, 44.31, 54.06, 64.00];
  const LIB_TRACKER_Y = 90.08;
  const FAS_SLOT_CENTERS = [212, 446, 680, 914, 1148, 1382];

  let activeChannel = "";
  let hideSecret = false;
  let pickedTile = -1;
  let pickedSeat = -1;
  let lastPhaseKey = "";
  const policyFx = newcomers(650);

  function reset() {
    activeChannel = "";
    hideSecret = false;
    pickedTile = -1;
    pickedSeat = -1;
    lastPhaseKey = "";
  }

  function policyWord(pol) {
    return pol === "liberal" ? "자유주의" : "파시스트";
  }

  function policyChipText(list) {
    return (list || []).map((p) => (p === "liberal" ? "자유" : "파시")).join("·");
  }

  function roleImg(role, seat) {
    if (role === "liberal") return `${ART}role-liberal.webp`;
    if (role === "hitler") return `${ART}role-hitler.webp`;
    // Alternate between the two official Mac Schubert Fascist portraits.
    return seat % 2 === 1 ? `${ART}role-fascist-toad.webp` : `${ART}role-fascist.webp`;
  }

  function partyImg(party) {
    return party === "liberal" ? `${ART}party-liberal.webp` : `${ART}party-fascist.webp`;
  }

  function tileImg(pol) {
    return pol === "liberal" ? `${ART}tile-liberal.webp` : `${ART}tile-fascist.webp`;
  }

  function openLicenseTab() {
    const modal = $("modal-rules-secrethitler");
    modal.classList.remove("hidden");
    modal.querySelectorAll(".tab-btn").forEach((b) => b.classList.toggle("active", b.dataset.tab === "sh-license"));
    modal.querySelectorAll(".tab-pane").forEach((p) => p.classList.toggle("active", p.id === "tab-sh-license"));
    const panel = modal.querySelector(".modal-panel");
    if (panel) panel.scrollTop = 0;
  }

  function wireStaticEvents() {
    const licBtn = $("sh-open-license");
    if (licBtn && !licBtn.dataset.wired) {
      licBtn.dataset.wired = "1";
      licBtn.addEventListener("click", openLicenseTab);
    }
  }

  function renderBanner(g) {
    const banner = $("sh-banner");
    const text = $("sh-banner-text");
    const nameOf = (s) => (g.players[s] ? g.players[s].name : "?");
    let mine = false;
    let msg = "";

    if (g.finished) {
      mine = true;
      msg = g.reason || "게임 종료!";
    } else if (g.isSpectator) {
      msg = "관전 중입니다. 사망·관전 채팅만 쓸 수 있습니다.";
    } else if (g.players[g.mySeat]?.dead) {
      msg = "처형되었습니다. 사망·관전 채팅만 쓸 수 있습니다.";
    } else if (g.phase === "nominate") {
      if (g.mySeat === g.president) {
        mine = true;
        msg = "대통령 후보입니다. 수상 후보를 골라 지명하세요.";
      } else {
        msg = `${nameOf(g.president)} 대통령이 수상 후보를 고르는 중입니다.`;
      }
    } else if (g.phase === "vote") {
      if (g.myVote < 0) {
        mine = true;
        msg = `${nameOf(g.president)} · ${nameOf(g.chancellor)} 정부에 투표하세요!`;
      } else {
        const done = g.players.filter((p) => !p.dead && p.voted).length;
        const alive = g.players.filter((p) => !p.dead).length;
        msg = `투표 완료 (${done}/${alive}명) — 모두 투표하면 동시에 공개됩니다.`;
      }
    } else if (g.phase === "president") {
      if (g.mySeat === g.president) {
        mine = true;
        msg = "법률 3장 중 버릴 1장을 고르세요. (대화 금지)";
      } else {
        msg = `${nameOf(g.president)} 대통령이 법률 3장 중 1장을 버리는 중입니다.`;
      }
    } else if (g.phase === "chancellor") {
      if (g.mySeat === g.chancellor) {
        mine = true;
        msg = g.canVeto
          ? "법률 1장을 제정하거나 거부권을 요청하세요. (대화 금지)"
          : "법률 2장 중 제정할 1장을 고르세요. (대화 금지)";
      } else {
        msg = `${nameOf(g.chancellor)} 수상이 법률 2장 중 1장을 제정하는 중입니다.`;
      }
    } else if (g.phase === "veto") {
      if (g.mySeat === g.president) {
        mine = true;
        msg = `${nameOf(g.chancellor)} 수상의 거부권 요청에 답하세요.`;
      } else {
        msg = `${nameOf(g.president)} 대통령이 거부권 요청에 답하는 중입니다.`;
      }
    } else if (g.phase === "power") {
      const info = POWER_INFO[g.power];
      if (g.mySeat === g.president) {
        mine = true;
        msg = info ? `대통령 권한 [${info.label}]을 사용하세요.` : "대통령 권한을 사용하세요.";
      } else {
        msg = `${nameOf(g.president)} 대통령이 [${info ? info.label : g.power}] 권한을 사용하는 중입니다.`;
      }
    }

    banner.className = `turn-banner${mine ? " my-turn" : ""}`;
    text.textContent = msg;
  }

  function renderRoleCard(g) {
    const box = $("sh-my-role");
    const me = g.mySeat >= 0 ? g.players[g.mySeat] : null;
    if (!me || !me.role) {
      box.classList.add("hidden");
      return;
    }
    box.classList.remove("hidden");

    const show = !hideSecret || g.finished;
    if (!show) {
      box.className = "sh-role-bar is-hidden";
      box.innerHTML = `
        <div class="sh-role-cards">
          <img class="sh-role-img" src="${ART}envelope.webp" alt="극비 정체 봉투" />
        </div>
        <div class="sh-role-copy">
          <div class="sh-role-head">정체 봉투 닫힘</div>
          <div class="sh-role-desc">옆 사람이 보지 못하게 가려 두었습니다.</div>
        </div>
        <button type="button" class="sh-privacy-btn" id="sh-toggle-secret">👁️ 보기</button>`;
    } else {
      const role = me.role;
      const party = me.party || (role === "liberal" ? "liberal" : "fascist");
      const desc =
        role === "liberal"
          ? "자유주의 법률 5장 또는 히틀러 처형으로 승리합니다."
          : role === "hitler"
            ? "파시스트 법률 6장, 또는 3장 이후 내가 수상이 되면 승리합니다."
            : "파시스트 법률 6장, 또는 3장 이후 히틀러가 수상이 되면 승리합니다.";

      const allyLines = [];
      if (role === "fascist") {
        const hitler = g.players.find((p) => p.role === "hitler");
        const mates = g.players.filter((p) => p.role === "fascist" && p.seat !== g.mySeat);
        if (hitler) allyLines.push(`히틀러: ${hitler.name}`);
        if (mates.length) allyLines.push(`동료: ${mates.map((m) => m.name).join(", ")}`);
      } else if (role === "hitler") {
        if (g.hitlerKnows) {
          const mate = g.players.find((p) => p.role === "fascist");
          if (mate) allyLines.push(`동료 파시스트: ${mate.name}`);
        } else {
          allyLines.push("동료 파시스트가 누구인지는 모릅니다.");
        }
      }

      box.className = `sh-role-bar role-${role}`;
      box.innerHTML = `
        <div class="sh-role-cards">
          <img class="sh-role-img" src="${roleImg(role, g.mySeat)}" alt="${ROLE_NAME[role]} 카드" />
          <img class="sh-role-img party" src="${partyImg(party)}" alt="${party === "liberal" ? "자유주의" : "파시스트"} 당원증" />
        </div>
        <div class="sh-role-copy">
          <div class="sh-role-head">
            <span>${ROLE_NAME[role]}</span>
            <span class="sh-party-stamp ${party}">당적: ${party === "liberal" ? "자유주의" : "파시스트"}</span>
          </div>
          <div class="sh-role-desc">${esc(desc)}</div>
          ${allyLines.length ? `<div class="sh-role-allies">${esc(allyLines.join(" · "))}</div>` : ""}
        </div>
        ${g.finished ? "" : `<button type="button" class="sh-privacy-btn" id="sh-toggle-secret">🙈 가리기</button>`}`;
    }

    const btn = $("sh-toggle-secret");
    if (btn) {
      btn.addEventListener("click", () => {
        hideSecret = !hideSecret;
        renderRoleCard(g);
        renderClues(g);
        renderSeats(g);
      });
    }
  }

  function renderBoards(room, g) {
    const n = g.players.length;
    const fasSrc = n <= 6 ? `${ART}board-fascist-56.webp` : n <= 8 ? `${ART}board-fascist-78.webp` : `${ART}board-fascist-910.webp`;
    const keys = [];
    for (let i = 0; i < g.liberal; i++) keys.push(`lib-${i}`);
    for (let i = 0; i < g.fascist; i++) keys.push(`fas-${i}`);
    policyFx.see(`${room.code}:${g.round > 0 ? 1 : 0}`, keys);

    // Tiles cover their whole slot; the arrows printed between slots are drawn again on top.
    const tiles = (kind, count, slot, top, ko) =>
      Array.from({ length: count }, (_, i) => {
        const [x, w] = [slot(i) + 5, slot(i + 1) - slot(i) - 10];
        const box = `left:${(x / 16).toFixed(2)}%;top:${top}%;width:${(w / 16).toFixed(2)}%;height:60.2%`;
        return `<img class="sh-board-tile" src="${ART}tile-${kind}-board.webp" alt="${ko} 법률 ${i + 1}" style="${box}" ${policyFx.attr(`${kind.slice(0, 3)}-${i}`, "pop")} />`;
      }).join("");
    const arrows = (src, count, last, slot, y) =>
      Array.from({ length: Math.min(count, last) }, (_, i) => `<img class="sh-board-img sh-board-arrow" src="${src}" alt="" style="clip-path:circle(1.75% at ${(slot(i + 1) / 16).toFixed(2)}% ${y}%)" />`).join("");
    const libSlot = (i) => 216 + 233.3 * i;
    const fasSlot = (i) => 95 + 235 * i;
    const libSrc = `${ART}board-liberal.webp`;
    const libTiles = tiles("liberal", g.liberal, libSlot, 19.9, "자유주의") + arrows(libSrc, g.liberal, 4, libSlot, 50);
    const fasTiles = tiles("fascist", g.fascist, fasSlot, 20.1, "파시스트") + arrows(fasSrc, g.fascist, 5, fasSlot, 50.2) +
      // The danger-zone rule is printed across slots 4-6 and must stay readable.
      (g.fascist > 3 ? `<img class="sh-board-img sh-board-arrow" src="${fasSrc}" alt="" style="clip-path:inset(23.6% 7.5% 72% 51.7% round 4px)" />` : "");

    const powerTips = g.powers
      .map((pwr, i) => {
        if (!pwr || i < g.fascist) return "";
        const info = POWER_INFO[pwr];
        const left = (((FAS_SLOT_CENTERS[i] - 108) / 1600) * 100).toFixed(2);
        return `<div class="sh-power-tip" style="left:${left}%;top:28%;width:13.5%;height:55%" title="${esc(`${info.label}: ${info.desc}`)}"></div>`;
      })
      .join("");

    const trackerIdx = Math.max(0, Math.min(3, g.tracker));
    const dangerLive = g.fascist >= 3;

    $("sh-boards").innerHTML = `
      <div class="sh-board-wrap lib">
        <img class="sh-board-img" src="${libSrc}" alt="자유주의 법률 보드" />
        ${libTiles}
        <span class="sh-wing-count draw" title="남은 법률 더미">${g.deckLeft}장</span>
        <span class="sh-wing-count discard" title="버린 법률 더미">${g.discarded}장</span>
        <div class="sh-tracker-token${trackerIdx === 3 ? " chaos" : ""}" style="left:${LIB_TRACKER_X[trackerIdx]}%;top:${LIB_TRACKER_Y}%" title="선거 트래커: ${trackerIdx}/3"></div>
      </div>
      <div class="sh-board-wrap fas${dangerLive ? " danger-live" : ""}">
        <img class="sh-board-img" src="${fasSrc}" alt="파시스트 법률 보드" />
        ${powerTips}
        ${fasTiles}
      </div>`;
    $("sh-board-status").innerHTML = `
        <span>자유주의 ${g.liberal}/5 · 파시스트 ${g.fascist}/6 · 선거 트래커 ${g.tracker}/3</span>
        ${dangerLive ? `<span class="live">⚠ 위험 구역 활성: 히틀러 수상 선출 시 파시스트 승리!</span>` : `<span>덱 ${g.deckLeft}장 · 버림 ${g.discarded}장</span>`}`;
  }

  // What the panel says while there is nothing for me to press.
  function waitingStage(g) {
    const nameOf = (s) => `<strong>${esc(g.players[s] ? g.players[s].name : "?")}</strong>`;
    const pres = nameOf(g.president);
    const chan = nameOf(g.chancellor);
    if (g.finished) return { title: "🏁 게임 종료", text: "좌석에서 모두의 정체를, 기록에서 실제로 오간 법률을 확인하세요." };
    if (g.phase === "nominate") return { title: "🏛️ 수상 지명을 기다리는 중", text: `${pres} 대통령 후보가 수상 후보를 고르고 있습니다.` };
    if (g.phase === "vote") {
      const alive = g.players.filter((p) => !p.dead);
      const text = `${alive.filter((p) => p.voted).length}/${alive.length}명이 투표했습니다. 모두 투표하면 동시에 공개됩니다.`;
      const img = g.myVote >= 0 ? `<img class="sh-my-ballot" src="${ART}ballot-${g.myVote === 1 ? "ja" : "nein"}.webp" alt="내 투표: ${g.myVote === 1 ? "찬성" : "반대"}" />` : "";
      return { title: g.myVote >= 0 ? `🗳️ 내 투표: ${g.myVote === 1 ? "찬성" : "반대"}` : "🗳️ 투표 중", text, img };
    }
    if (g.phase === "president") return { title: "📜 비공개 입법 중", text: `${pres} 대통령이 법률 3장 중 버릴 1장을 고르고 있습니다.` };
    if (g.phase === "chancellor") return { title: "⚖️ 비공개 입법 중", text: `${chan} 수상이 법률 2장 중 제정할 1장을 고르고 있습니다.` };
    if (g.phase === "veto") return { title: "✋ 거부권 요청", text: `${pres} 대통령이 ${chan} 수상의 거부권 요청에 답하고 있습니다.` };
    const info = POWER_INFO[g.power];
    return { title: `⚡ ${info ? info.label : "대통령 권한"}`, text: `${pres} 대통령이 권한을 쓰고 있습니다.` };
  }

  // The same choice as pressing a seat, but next to the confirm button: on a
  // phone the seats are a scroll away.
  function pickButtons(g) {
    return g.players
      .filter((p) => p.canPick)
      .map((p) => `<button type="button" class="sh-pick${pickedSeat === p.seat ? " picked" : ""}" data-sh-pick="${p.seat}" aria-pressed="${pickedSeat === p.seat}">${esc(p.name)}</button>`)
      .join("");
  }

  function renderStage(g) {
    const el = $("sh-actions");
    const nameOf = (s) => (g.players[s] ? g.players[s].name : "?");
    let html = "";

    if (!g.finished && !g.isSpectator && !g.players[g.mySeat]?.dead) {
      if (g.phase === "nominate" && g.mySeat === g.president) {
        const pickedName = pickedSeat >= 0 ? nameOf(pickedSeat) : "";
        html = `
          <div class="sh-stage-title">🏛️ 수상 후보 지명</div>
          <div class="sh-stage-sub">수상 후보를 고른 뒤 확정하세요. 좌석을 눌러도 됩니다.</div>
          <div class="sh-picks">${pickButtons(g)}</div>
          <div class="sh-stage-actions">
            <button type="button" class="btn btn-primary" id="sh-btn-nominate" ${pickedSeat >= 0 ? "" : "disabled"}>
              ${pickedSeat >= 0 ? `${esc(pickedName)}님을 수상 후보로 지명` : "수상 후보를 고르세요"}
            </button>
          </div>`;
      } else if (g.phase === "vote") {
        if (g.myVote < 0) {
          html = `
            <div class="sh-stage-title">🗳️ 정부 찬반 투표 (${esc(nameOf(g.president))} 대통령 · ${esc(nameOf(g.chancellor))} 수상)</div>
            <div class="sh-stage-sub">과반수(동률은 부결)가 찬성(ja!)해야 출범합니다. 모두 투표하면 동시에 공개됩니다.</div>
            <div class="sh-ballots">
              <button type="button" class="sh-ballot-btn" data-sh-vote="1" aria-label="ja! 찬성 투표"><img src="${ART}ballot-ja.webp" alt="ja! 찬성" /></button>
              <button type="button" class="sh-ballot-btn" data-sh-vote="0" aria-label="nein 반대 투표"><img src="${ART}ballot-nein.webp" alt="nein 반대" /></button>
            </div>`;
        }
      } else if (g.phase === "president" && g.mySeat === g.president && g.hand) {
        const validPick = pickedTile >= 0 && pickedTile < g.hand.length;
        html = `
          <div class="sh-stage-title">📜 버릴 법률 1장을 고르세요</div>
          <div class="sh-stage-sub">선택한 1장은 비공개로 버리고, 나머지 2장을 <strong>${esc(nameOf(g.chancellor))}</strong> 수상에게 넘깁니다.</div>
          <div class="sh-hand">
            ${g.hand
              .map(
                (pol, i) => `<button type="button" class="sh-hand-card${pickedTile === i ? " picked" : ""}" data-sh-tile="${i}" aria-label="${policyWord(pol)} 법률 ${i + 1}"><img src="${tileImg(pol)}" alt="${policyWord(pol)} 법률" /></button>`
              )
              .join("")}
          </div>
          <div class="sh-stage-actions">
            <button type="button" class="btn btn-danger" id="sh-btn-discard" ${validPick ? "" : "disabled"}>
              ${validPick ? `${policyWord(g.hand[pickedTile])} 1장 버리고 2장 넘기기` : "버릴 카드를 누르세요"}
            </button>
          </div>`;
      } else if (g.phase === "chancellor" && g.mySeat === g.chancellor && g.hand) {
        const validPick = pickedTile >= 0 && pickedTile < g.hand.length;
        html = `
          <div class="sh-stage-title">⚖️ 제정할 법률 1장을 고르세요</div>
          <div class="sh-stage-sub">선택한 1장이 보드에 올라가고 나머지 1장은 버려집니다.${g.canVeto ? " (5장 이상 제정: 거부권 요청 가능)" : ""}</div>
          <div class="sh-hand">
            ${g.hand
              .map(
                (pol, i) => `<button type="button" class="sh-hand-card${pickedTile === i ? " picked" : ""}" data-sh-tile="${i}" aria-label="${policyWord(pol)} 법률 ${i + 1}"><img src="${tileImg(pol)}" alt="${policyWord(pol)} 법률" /></button>`
              )
              .join("")}
          </div>
          <div class="sh-stage-actions">
            <button type="button" class="btn btn-primary" id="sh-btn-enact" ${validPick ? "" : "disabled"}>
              ${validPick ? `${policyWord(g.hand[pickedTile])} 제정하기` : "제정할 카드를 누르세요"}
            </button>
            ${g.canVeto ? `<button type="button" class="btn btn-secondary" id="sh-btn-veto">✋ 거부권 요청</button>` : ""}
          </div>`;
      } else if (g.phase === "veto" && g.mySeat === g.president) {
        html = `
          <div class="sh-stage-title">✋ 거부권(Veto) 요청 도착</div>
          <div class="sh-stage-sub">${esc(nameOf(g.chancellor))} 수상이 두 법률을 모두 버리길 원합니다. 동의하면 선거 트래커가 1칸 오릅니다.</div>
          <div class="sh-stage-actions">
            <button type="button" class="btn btn-primary" data-sh-veto="1">동의 (2장 모두 버리기)</button>
            <button type="button" class="btn btn-danger" data-sh-veto="0">거절 (1장 제정 강제)</button>
          </div>`;
      } else if (g.phase === "power" && g.mySeat === g.president) {
        if (g.power === "peek") {
          const cards = g.peekCards || [];
          html = `
            <div class="sh-stage-title">🗂️ 법률 미리보기 (덱 맨 위 3장)</div>
            <div class="sh-stage-sub">순서는 바뀌지 않습니다. 확인이 끝나면 다음 라운드로 넘기세요.</div>
            <div class="sh-hand">
              ${cards
                .map(
                  (pol, i) => `<div class="sh-hand-card static"><span class="sh-peek-pos">${i === 0 ? "1번째 (맨 위)" : `${i + 1}번째`}</span><img src="${tileImg(pol)}" alt="${policyWord(pol)} 법률" /></div>`
                )
                .join("")}
            </div>
            <div class="sh-stage-actions">
              <button type="button" class="btn btn-primary" id="sh-btn-peek-done">확인 완료 → 다음 라운드로</button>
            </div>`;
        } else {
          const info = POWER_INFO[g.power];
          const pickedName = pickedSeat >= 0 ? nameOf(pickedSeat) : "";
          const verb = g.power === "execute" ? "처형하기" : g.power === "special" ? "다음 대통령으로 지목" : "당적 조사하기";
          const btnCls = g.power === "execute" ? "btn-danger" : "btn-primary";
          html = `
            <div class="sh-stage-title">⚡ ${esc(info ? info.label : g.power)}</div>
            <div class="sh-stage-sub">${esc(info ? info.desc : "")}</div>
            <div class="sh-picks">${pickButtons(g)}</div>
            <div class="sh-stage-actions">
              <button type="button" class="btn ${btnCls}" id="sh-btn-power" ${pickedSeat >= 0 ? "" : "disabled"}>
                ${pickedSeat >= 0 ? `${esc(pickedName)}님 ${verb}` : "대상을 고르세요"}
              </button>
            </div>`;
        }
      }
    }

    el.classList.toggle("idle", !html);
    if (!html) {
      const w = waitingStage(g);
      el.innerHTML = `<div class="sh-stage-title">${w.title}</div><div class="sh-stage-sub">${w.text}</div>${w.img || ""}`;
      return;
    }
    el.innerHTML = html;

    el.querySelectorAll("[data-sh-vote]").forEach((btn) => {
      btn.addEventListener("click", () => sendAction("vote", { yes: btn.dataset.shVote === "1" }));
    });
    el.querySelectorAll("[data-sh-tile]").forEach((btn) => {
      btn.addEventListener("click", () => {
        pickedTile = Number(btn.dataset.shTile);
        renderStage(g);
      });
    });
    el.querySelectorAll("[data-sh-pick]").forEach((btn) => {
      btn.addEventListener("click", () => {
        pickedSeat = Number(btn.dataset.shPick);
        renderSeats(g);
        renderStage(g);
      });
    });
    el.querySelectorAll("[data-sh-veto]").forEach((btn) => {
      btn.addEventListener("click", () => sendAction("veto_reply", { yes: btn.dataset.shVeto === "1" }));
    });

    const nomBtn = $("sh-btn-nominate");
    if (nomBtn) nomBtn.addEventListener("click", () => sendAction("nominate", { seat: pickedSeat }));
    const disBtn = $("sh-btn-discard");
    if (disBtn) disBtn.addEventListener("click", () => sendAction("discard", { index: pickedTile }));
    const enaBtn = $("sh-btn-enact");
    if (enaBtn) enaBtn.addEventListener("click", () => sendAction("enact", { index: pickedTile }));
    const vetoBtn = $("sh-btn-veto");
    if (vetoBtn) vetoBtn.addEventListener("click", () => sendAction("veto"));
    const peekBtn = $("sh-btn-peek-done");
    if (peekBtn) peekBtn.addEventListener("click", () => sendAction("power"));
    const pwrBtn = $("sh-btn-power");
    if (pwrBtn) pwrBtn.addEventListener("click", () => sendAction("power", { seat: pickedSeat }));
  }

  function renderSeats(g) {
    const canActPick =
      !g.finished &&
      !g.isSpectator &&
      !g.players[g.mySeat]?.dead &&
      ((g.phase === "nominate" && g.mySeat === g.president) || (g.phase === "power" && g.power !== "peek" && g.mySeat === g.president));

    const showRoles = !hideSecret || g.finished;

    // Full rows: 5 | 3+3 | 4+3 | 4+4 | 5+4 | 5+5, fewer columns where they do not fit.
    const n = g.players.length;
    $("sh-players").style.setProperty("--sh-cols", n === 6 ? 3 : n === 7 || n === 8 ? 4 : 5);
    $("sh-players").innerHTML = g.players
      .map((p) => {
        const pickable = canActPick && p.canPick;
        const cls = ["sh-seat"];
        if (p.seat === g.mySeat) cls.push("me");
        if (p.dead) cls.push("dead");
        if (pickable) cls.push("pickable");
        if (pickable && pickedSeat === p.seat) cls.push("picked");

        const placards = [];
        if (p.seat === g.president && !g.finished) {
          placards.push(`<span class="sh-placard president" role="img" aria-label="대통령"></span>`);
        }
        if (p.seat === g.chancellor && !g.finished) {
          placards.push(`<span class="sh-placard chancellor" role="img" aria-label="수상"></span>`);
        }

        const tags = [];
        if (!g.finished && !p.dead && p.seat === g.nextNormal && p.seat !== g.president) {
          tags.push(`<span class="sh-tag next">다음 차례</span>`);
        }
        const termLimited =
          !g.finished &&
          !p.dead &&
          (p.seat === g.lastChancellor || (p.seat === g.lastPresident && g.players.filter((x) => !x.dead).length > 5));
        if (termLimited && g.phase === "nominate" && p.seat !== g.president) tags.push(`<span class="sh-tag term">연임 제한</span>`);
        if (p.notHitler && !g.finished) tags.push(`<span class="sh-tag safe">히틀러 아님</span>`);
        if (p.dead) tags.push(`<span class="sh-tag dead">💀 ${p.deathRound}R 처형</span>`);

        if (showRoles && p.role && !g.finished && p.seat !== g.mySeat) {
          if (p.role === "hitler") tags.push(`<span class="sh-tag role-hitler">히틀러</span>`);
          else if (p.role === "fascist") tags.push(`<span class="sh-tag party-fas">파시스트</span>`);
        } else if (showRoles && p.knownParty && !g.finished) {
          tags.push(`<span class="sh-tag ${p.knownParty === "liberal" ? "party-lib" : "party-fas"}">조사: ${p.knownParty === "liberal" ? "자유" : "파시"}</span>`);
        } else if (p.investigated && !g.finished) {
          tags.push(`<span class="sh-tag inspected">🔍 조사됨</span>`);
        }

        const portrait = g.finished && p.role ? `<img class="sh-seat-portrait" src="${roleImg(p.role, p.seat)}" alt="" />` : "";
        if (portrait) tags.unshift(`<span class="sh-tag ${p.role === "hitler" ? "role-hitler" : p.role === "fascist" ? "party-fas" : "party-lib"}">${ROLE_NAME[p.role]}</span>`);

        let voteHTML = "";
        if (g.phase === "vote" && !p.dead) {
          voteHTML = p.voted ? `<span class="sh-mini-ballot hidden-vote">완료</span>` : `<span class="sh-mini-ballot">대기</span>`;
        } else if (g.lastVote && g.lastVote.votes[p.seat] >= 0) {
          const yes = g.lastVote.votes[p.seat] === 1;
          voteHTML = `<img class="sh-mini-ballot-img" src="${ART}${yes ? "ballot-ja" : "ballot-nein"}.webp" alt="${yes ? "찬성" : "반대"}" />`;
        }

        const inner = `
          <div class="sh-seat-top">
            <span class="sh-seat-num">${p.seat === g.mySeat ? "나" : p.seat + 1}</span>
            <span class="sh-seat-name">${esc(p.name)}</span>
            ${voteHTML}
          </div>
          <div class="sh-seat-row">${portrait}${placards.join("")}<div class="sh-tags">${tags.join("")}</div></div>`;

        return pickable
          ? `<button type="button" class="${cls.join(" ")}" data-sh-seat="${p.seat}">${inner}</button>`
          : `<div class="${cls.join(" ")}">${inner}</div>`;
      })
      .join("");

    $("sh-players")
      .querySelectorAll("[data-sh-seat]")
      .forEach((btn) => {
        btn.addEventListener("click", () => {
          pickedSeat = Number(btn.dataset.shSeat);
          renderSeats(g);
          renderStage(g);
        });
      });
  }

  function renderClues(g) {
    const card = $("sh-clue-card");
    const list = g.seen || [];
    card.classList.toggle("hidden", g.isSpectator);
    if (g.isSpectator) return;
    if (!list.length || (hideSecret && !g.finished)) {
      $("sh-clues").innerHTML = `<div class="muted small">${list.length ? "정체와 함께 가려 두었습니다." : "직접 본 법률과 조사 결과가 여기에 쌓입니다."}</div>`;
      return;
    }
    const nameOf = (s) => (g.players[s] ? g.players[s].name : "?");
    $("sh-clues").innerHTML = list
      .slice()
      .reverse()
      .map((s) => {
        let text = "";
        let thumb = "";
        if (s.kind === "president") text = `대통령: 뽑음 [${policyChipText(s.policies)}] → ${nameOf(s.seat)}에게 [${policyChipText(s.passed)}] 전달`;
        else if (s.kind === "chancellor") text = `수상: ${nameOf(s.seat)}에게서 [${policyChipText(s.policies)}] 받음 → ${policyWord(s.enacted)} 제정`;
        else if (s.kind === "veto") text = `수상: ${nameOf(s.seat)}에게서 [${policyChipText(s.policies)}] 받음 → 거부권 통과`;
        else if (s.kind === "peek") text = `법률 보기: 맨 위부터 [${policyChipText(s.policies)}]`;
        else if (s.kind === "investigate") {
          text = `당적 조사: ${nameOf(s.seat)} = ${s.party === "liberal" ? "자유주의" : "파시스트"}`;
          thumb = `<img class="sh-clue-thumb" src="${partyImg(s.party)}" alt="당적 카드" />`;
        }
        return `<div class="tb-log-item clue sh-clue-row">${thumb}<span>[${s.round}R] ${esc(text)}</span></div>`;
      })
      .join("");
  }

  function renderHistory(g) {
    const el = $("sh-history");
    const list = g.history || [];
    if (!list.length) {
      el.innerHTML = `<div class="muted small">아직 끝난 선거가 없습니다.</div>`;
      return;
    }
    const nameOf = (s) => (g.players[s] ? g.players[s].name : "?");
    el.innerHTML = list
      .slice()
      .reverse()
      .map((r) => {
        const ja = r.votes.filter((v) => v === 1).length;
        const nein = r.votes.filter((v) => v === 0).length;
        const votersJa = r.votes.map((v, i) => (v === 1 ? nameOf(i) : "")).filter(Boolean);
        const votersNein = r.votes.map((v, i) => (v === 0 ? nameOf(i) : "")).filter(Boolean);
        const outcomePol = r.enacted || r.chaosPolicy || "";
        const itemCls = outcomePol === "liberal" ? " liberal" : outcomePol === "fascist" ? " fascist" : "";

        let result = r.elected ? "정부 출범" : "부결";
        if (r.vetoed) result = "거부권 (2장 폐기)";
        else if (r.enacted) result = `${policyWord(r.enacted)} 제정`;
        if (r.chaosPolicy) result += ` · 혼란: ${policyWord(r.chaosPolicy)} 제정`;

        const extras = [];
        if (r.power) {
          const pl = POWER_INFO[r.power]?.label || r.power;
          extras.push(r.target >= 0 ? `${pl}: ${nameOf(r.target)}` : pl);
        }
        if (r.reshuffled) extras.push("덱 재셔플");

        let truth = "";
        if (g.finished && (r.drawn?.length || r.peeked?.length || r.investigatedParty)) {
          const parts = [];
          if (r.drawn?.length) parts.push(`뽑음 ${policyChipText(r.drawn)}`);
          if (r.passed?.length) parts.push(`넘김 ${policyChipText(r.passed)}`);
          if (r.peeked?.length) parts.push(`미리보기 ${policyChipText(r.peeked)}`);
          if (r.investigatedParty) parts.push(`조사결과 ${r.investigatedParty === "liberal" ? "자유" : "파시"}`);
          truth = `<div class="sh-hist-truth">진실: ${esc(parts.join(" · "))}</div>`;
        }

        return `<div class="sh-hist-item${itemCls}">
          <div class="sh-hist-head">
            <span>${r.round}R · ${esc(nameOf(r.president))} → ${esc(nameOf(r.chancellor))}</span>
            <span>${esc(result)}</span>
          </div>
          <div class="sh-hist-meta">찬성 ${ja} (${esc(votersJa.join(", ") || "-")}) · 반대 ${nein} (${esc(votersNein.join(", ") || "-")})${extras.length ? ` · ${esc(extras.join(" · "))}` : ""}</div>
          ${truth}
        </div>`;
      })
      .join("");
  }

  function renderChatControls(room, g) {
    const tabs = $("sh-chat-tabs");
    const locked = $("sh-chat-locked");
    const input = $("sh-chat-input");
    const btn = $("sh-chat-form").querySelector("button[type='submit']");
    const chans = room.chatChannels || [];

    if (room.chatLocked) {
      tabs.innerHTML = "";
      locked.textContent = "📜 입법 중에는 대통령과 수상이 말할 수 없습니다.";
      locked.classList.remove("hidden");
      input.disabled = true;
      btn.disabled = true;
      input.placeholder = "입법 회기 중에는 대화할 수 없습니다...";
      activeChannel = "";
      return;
    }

    locked.classList.add("hidden");
    input.disabled = false;
    btn.disabled = false;
    if (!chans.some((c) => c.id === activeChannel)) {
      activeChannel = chans.length ? chans[0].id : "";
    }
    tabs.innerHTML = chans
      .map((c) => `<button type="button" class="tb-chan-btn chan-${esc(c.id)} ${c.id === activeChannel ? "active" : ""}" data-chan="${esc(c.id)}">${esc(c.label)}</button>`)
      .join("");
    tabs.querySelectorAll("[data-chan]").forEach((el) => {
      el.addEventListener("click", () => {
        activeChannel = el.dataset.chan;
        renderChatControls(room, g);
      });
    });
    const cur = chans.find((c) => c.id === activeChannel);
    input.placeholder = cur ? `[${cur.label}] 메시지 입력...` : "메시지를 입력하세요...";
    if (!g.finished && g.isSpectator) input.placeholder = "사망·관전 채팅 (생존자에게 안 보임)";
  }

  function render(room) {
    const g = room.game;
    if (!g) return;
    wireStaticEvents();

    const key = `${g.round}:${g.phase}`;
    if (key !== lastPhaseKey) {
      lastPhaseKey = key;
      pickedTile = -1;
      pickedSeat = -1;
    }

    $("sh-room-badge").textContent = `방 ${room.code}`;
    $("sh-phase-badge").textContent = `${g.round}R · ${PHASE_LABEL[g.phase] || g.phase}`;
    $("sh-spectator-badge").classList.toggle("hidden", !g.isSpectator);
    W().updateTimerBadge();

    renderBanner(g);
    renderRoleCard(g);
    renderBoards(room, g);
    renderStage(g);
    renderSeats(g);
    renderClues(g);
    renderHistory(g);
    renderChatControls(room, g);

    if (g.finished) {
      const byId = {};
      g.players.forEach((p) => (byId[p.id] = p));
      W().renderResultModal({
        standings: (g.standings || []).map((s) => {
          const p = byId[s.playerId] || {};
          const icon = p.role === "hitler" ? "👑" : p.role === "fascist" ? "💀" : "🕊️";
          return {
            ...s,
            name: `${s.name} · ${icon} ${ROLE_NAME[p.role] || ""}${p.dead ? " (처형)" : ""}`,
            medal: s.score === 1 ? "🏆" : "·",
            scoreLabel: s.score === 1 ? "승리" : "패배",
          };
        }),
      });
      $("result-title").textContent = g.reason || "게임 종료!";
      $("result-subtitle").textContent = g.winner === "liberal" ? "🕊️ 자유주의 진영 승리" : "💀 파시스트 진영 승리";
    }
  }

  function resultNote(room) {
    const g = room.game;
    if (!g || !g.finished) return "";
    const hitler = g.players.find((p) => p.role === "hitler");
    const fascists = g.players.filter((p) => p.role === "fascist").map((p) => esc(p.name));
    const parts = [];
    if (hitler) parts.push(`👑 히틀러: <b>${esc(hitler.name)}</b>`);
    if (fascists.length) parts.push(`💀 파시스트: ${fascists.join(", ")}`);
    return `${parts.join(" · ")}<br><small class="muted">‘복기하기’에서 정부별 뽑은 법률과 넘긴 법률의 진실을 볼 수 있습니다.</small>`;
  }

  function openTutorial() {
    const G = window.Guide;
    const { yes, no, btn, seat, row, chip, arrow, cap } = G;
    const NAMES = ["나", "민수", "지영", "하늘", "도윤", "서아", "유진"];
    const table = (o = {}) =>
      `<div class="gd-seats">${NAMES.map((n) => {
        const note = (o.note || {})[n] || "";
        const dead = (o.dead || []).includes(n);
        const cls = `${dead ? "dead" : ""} ${(o.hot || []).includes(n) ? "hot" : ""} ${(o.bad || []).includes(n) ? "bad" : ""}`;
        return seat(n, { icon: n === "나" ? "🕊️" : "👤", note: dead ? "처형됨" : note, cls, what: dead || n === "나" ? "" : o.what, off: o.off });
      }).join("")}</div>`;

    G.open({
      title: "🎓 시크릿 히틀러 튜토리얼",
      sub: "Secret Hitler 공식 규칙 · 원작 아트 한국어판 (CC BY-NC-SA 4.0)",
      steps: [
        {
          h: "정체 봉투와 승리 조건",
          d: "7명 중 **자유주의자 4명, 파시스트 2명, 히틀러 1명**이 있습니다. 먼저 내 정체 봉투를 열어 확인해 보세요. 7-10인 게임에서는 히틀러도 파시스트가 누구인지 모릅니다.",
          play: {
            init: () => ({}),
            view: (s, done) =>
              row(
                done
                  ? `<img class="sh-tut-img" src="${ART}role-liberal.webp" alt="자유주의자" /><img class="sh-tut-img" src="${ART}party-liberal.webp" alt="자유주의 당원증" />`
                  : `<button type="button" class="sh-tut-pick" data-gd="open" aria-label="정체 봉투 열기"><img class="sh-tut-img" src="${ART}envelope.webp" alt="정체 봉투" /></button>`
              ) + row(chip("자유: 5장 제정 or 히틀러 처형"), chip("파시: 6장 제정 or 3장+ 히틀러 수상", "gold")),
            act: () => yes("나는 **자유주의자**입니다! 파시스트는 서로와 히틀러를 알고 있지만, 자유주의자는 아무도 모릅니다. (5-6인에서는 히틀러도 파시스트 1명을 압니다.)"),
            solve: [["open"]],
          },
        },
        {
          h: "정부 선거 (ja! / nein)",
          d: "대통령 후보가 수상을 지명하면 **생존자 전원**이 찬반을 동시에 공개합니다. 동률은 부결이고, 3번 연속 무산되면 혼란으로 덱 맨 위 법률이 강제 제정됩니다. 지금 **민수-지영** 정부에 투표해 보세요.",
          play: {
            init: () => ({ v: "" }),
            view: (s, done) =>
              row(chip("대통령: 민수"), arrow("→"), chip("수상: 지영"), chip("선거 트래커 2/3", "gold")) +
              row(
                `<button type="button" class="sh-tut-pick" data-gd="vote" data-arg="ja" ${done ? "disabled" : ""}><img class="sh-tut-ballot" src="${ART}ballot-ja.webp" alt="ja! 찬성" /></button>`,
                `<button type="button" class="sh-tut-pick" data-gd="vote" data-arg="nein" ${done ? "disabled" : ""}><img class="sh-tut-ballot" src="${ART}ballot-nein.webp" alt="nein 반대" /></button>`
              ) +
              cap("직전 선출된 대통령과 수상은 연임 제한으로 다음 수상 후보가 될 수 없습니다."),
            act(s, what, arg) {
              s.v = arg;
              if (arg === "ja") return yes("과반 찬성으로 정부가 출범합니다! 참고로 직전 부결 횟수가 2회일 때 반대로 부결시키면 혼란이 발생해 연임 제한이 초기화됩니다.");
              return yes("부결되었습니다! 트래커가 3칸에 도달했으므로 **혼란**이 일어나 덱 맨 위 법률이 권한 없이 제정되고 연임 제한이 모두 풀립니다.");
            },
            solve: [["vote", "ja"]],
          },
        },
        {
          h: "입법 회기: 대통령의 선택",
          d: "선출된 대통령은 덱에서 **3장**을 뽑아 **1장을 버리고 2장을 수상에게 넘깁니다**. 회기 중에는 말과 리액션이 잠깁니다. 자유주의 법률을 살리려면 어느 카드를 버려야 할까요?",
          play: {
            init: () => ({}),
            view: (s, done) =>
              row(
                `<button type="button" class="sh-tut-pick" data-gd="drop" data-arg="0" ${done ? "disabled" : ""}><img class="sh-tut-img" src="${ART}tile-liberal.webp" alt="자유주의 법률" /></button>`,
                `<button type="button" class="sh-tut-pick" data-gd="drop" data-arg="1" ${done ? "disabled" : ""}><img class="sh-tut-img" src="${ART}tile-fascist.webp" alt="파시스트 법률" /></button>`,
                `<button type="button" class="sh-tut-pick" data-gd="drop" data-arg="2" ${done ? "disabled" : ""}><img class="sh-tut-img" src="${ART}tile-fascist.webp" alt="파시스트 법률" /></button>`
              ) + cap("1장을 버리면 남은 2장이 수상에게 비공개로 전달됩니다."),
            act: (s, what, arg) =>
              arg === "0"
                ? no("자유주의 법률을 버리면 파시스트 법률 2장만 넘어가게 됩니다. 파시스트 법률을 버리세요!")
                : yes("파시스트 1장을 버리고 **자유 1장·파시 1장**을 수상에게 넘겼습니다! 이제 수상은 자유주의 법률을 제정할 수 있습니다."),
            solve: [["drop", "1"]],
          },
        },
        {
          h: "엇갈린 진술과 17장 덱 세기",
          d: "방금 **자유 1·파시 1**을 넘겼는데, 수상 **지영**이 파시스트 법률을 제정하더니 “대통령이 파시 2장을 줬다!”라고 주장합니다. 어떻게 대응할까요?",
          play: {
            init: () => ({}),
            view: () =>
              `<div class="gd-says">${[
                ["truth", "“아니, 자유 1·파시 1을 넘겼어! 지영이 거짓말 중이야.”"],
                ["quiet", "“덱이 원래 나빴나 보네.” (그냥 넘어간다)"],
              ]
                .map(([k, t]) => btn("say", k, t))
                .join("")}</div>` + cap("법률 덱은 항상 자유주의 6장, 파시스트 11장으로 총 17장입니다."),
            act: (s, what, arg) =>
              arg === "truth"
                ? yes("정확합니다! 다른 사람들은 둘 중 누가 거짓말하는지 모르지만, **최소 한 명은 파시스트**라는 확실한 단서가 생겼습니다.")
                : no("그냥 넘어가면 파시스트가 계속 거짓말하며 법률을 올립니다. 자유주의자는 사실을 말하고 기록을 비교해야 합니다."),
            solve: [["say", "truth"]],
          },
        },
        {
          h: "대통령 권한: 당적 조사",
          d: "파시스트 법률이 제정되면 대통령이 권한을 씁니다. **당적 조사**는 상대의 비밀 역할이 아니라 **정당 당원증**만 보여 줍니다. 의심스러운 **지영**을 조사해 보세요.",
          play: {
            init: () => ({}),
            view: (s, done) =>
              (done ? row(`<img class="sh-tut-img" src="${ART}party-fascist.webp" alt="파시스트 당원증" />`) : "") +
              table({ what: "check", off: done, bad: done ? ["지영"] : [], note: done ? { 지영: "당적: 파시스트" } : {} }),
            act: (s, what, name) =>
              name === "지영"
                ? yes("지영의 당적은 **파시스트**입니다! 단, **히틀러도 당적 카드에는 파시스트**로 적혀 있어 일반 파시스트인지 히틀러인지는 직접 추리해야 합니다.")
                : no("아까 진술이 엇갈렸던 **지영**을 조사해 보세요."),
            solve: [["check", "지영"]],
          },
        },
        {
          h: "위험 구역과 처형",
          d: "파시스트 법률이 **3장** 제정되었습니다. 그 뒤에 수상으로 선출된 사람은 **히틀러가 아님**이 증명됩니다. 이제 처형 권한으로 진짜 히틀러를 멈춰 보세요!",
          play: {
            init: () => ({}),
            view: (s, done) =>
              row(chip("파시스트 3/6 · 위험 구역 활성", "gold")) +
              table({
                what: "kill",
                off: done,
                dead: done ? ["하늘"] : [],
                note: { 민수: "✓ 히틀러 아님", 지영: "일반 파시스트", 도윤: "✓ 히틀러 아님", 하늘: "가장 의심됨" },
              }),
            act: (s, what, name) =>
              name === "하늘"
                ? yes("🎯 하늘이 히틀러였습니다! **자유주의 진영 승리!** 위험 구역에서는 선출된 비(非)히틀러 수상을 제외해 나가면 범위를 좁힐 수 있습니다.")
                : name === "민수" || name === "도윤"
                  ? no("3장 제정 뒤 수상으로 선출되어 **히틀러가 아님이 확정**된 사람입니다.")
                  : name === "지영"
                    ? no("지영은 **일반 파시스트**입니다. 처형해도 게임이 끝나지 않습니다. 히틀러를 찾아야 합니다.")
                    : no(`${name}도 후보일 수 있지만, 지금까지 가장 의심스러운 사람은 **하늘**입니다. 하늘을 처형해 보세요.`),
            solve: [["kill", "하늘"]],
          },
        },
      ],
    });
  }

  window.GameRegistry.register({
    id: "secrethitler",
    // Official Secret Hitler CC BY-NC-SA 4.0 box cover emblem (skull & snake).
    icon: `<image href="secrethitler/icon.webp" width="40" height="40" preserveAspectRatio="xMidYMid meet"/>`,
    view: "secrethitler",
    prefix: "sh",
    render,
    reset,
    chatChannel: () => activeChannel,
    resultNote,
    openTutorial,
    rulesModal: "modal-rules-secrethitler",
    brief: {
      lines: [
        "**자유주의자**는 법률 5장을 제정하거나 **히틀러를 처형**하면 이깁니다.",
        "**파시스트**는 법률 6장을 제정하거나 **3장 이후 히틀러를 수상**으로 세우면 이깁니다.",
        "매 라운드 **투표(찬성/반대)**로 정부를 세우고, 비공개로 처리된 법률과 대통령 권한으로 거짓말을 찾아내세요.",
      ],
      pic: () => `<img src="${ART}box.webp" alt="시크릿 히틀러 공식 박스 아트 한국어판" class="sh-box-hero" />`,
    },
    options: { turnTimer: true, showTips: false, defaultMaxPlayers: 7 },
  });
})();
