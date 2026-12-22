// Interactive 5-step Yacht Dice tutorial (runs locally in browser).
(function () {
  const PIP_MAP = {
    1: [4],
    2: [0, 8],
    3: [0, 4, 8],
    4: [0, 2, 6, 8],
    5: [0, 2, 4, 6, 8],
    6: [0, 2, 3, 5, 6, 8],
  };

  function makeDieHTML(value, opts = {}) {
    const { held = false, suggested = false, interactive = true, empty = false, idx = 0 } = opts;
    const classes = ["die-btn"];
    if (empty || !value) classes.push("empty");
    if (held) classes.push("held");
    if (suggested) classes.push("suggested");
    let inner = "?";
    if (!empty && value >= 1 && value <= 6) {
      const pips = PIP_MAP[value];
      inner = "";
      for (let i = 0; i < 9; i++) {
        if (pips.includes(i)) {
          inner += `<span class="pip${value === 1 ? " one" : ""}"></span>`;
        } else {
          inner += `<span></span>`;
        }
      }
    }
    const tagClass = held ? "show-held" : suggested ? "show-suggest" : "";
    const tagText = held ? "고정" : suggested ? "추천" : "";
    return `
      <div class="die-slot">
        <button type="button" class="${classes.join(" ")}" data-tut-die="${idx}" ${interactive ? "" : "disabled"}>
          ${inner}
        </button>
        <span class="die-tag ${tagClass}">${tagText}</span>
      </div>
    `;
  }

  const steps = [
    {
      badge: "STEP 1 / 5",
      heading: "주사위 5개를 굴려보세요",
      desc: "요트 다이스는 내 차례에 주사위 5개를 최대 3번 굴리고, 점수표 12칸 중 한 칸에 점수를 적습니다. 12칸을 모두 채웠을 때 합계가 가장 높은 사람이 이겨요. 아래 [주사위 굴리기] 버튼을 눌러보세요!",
      init() {
        return { dice: [0, 0, 0, 0, 0], held: [false, false, false, false, false], rollsLeft: 3, done: false, feedback: "" };
      },
      renderSlots: () => "",
      onRoll(st) {
        st.dice = [6, 6, 6, 2, 4];
        st.rollsLeft = 2;
        st.done = true;
        st.feedback = "잘했어요! 이제 2번 더 다시 굴릴 기회가 남았습니다. 다음 단계에서 주사위를 고정해볼게요.";
        return st;
      },
    },
    {
      badge: "STEP 2 / 5",
      heading: "마음에 드는 눈을 고정하고 다시 굴리기",
      desc: "6이 벌써 3개 나왔네요! 노란 테두리가 표시된 6 주사위 3개를 모두 클릭해 고정한 뒤 [주사위 굴리기]를 눌러보세요.",
      init() {
        return {
          dice: [6, 6, 6, 2, 4],
          held: [false, false, false, false, false],
          suggested: [0, 1, 2],
          rollsLeft: 2,
          done: false,
          feedback: "",
        };
      },
      canHold: true,
      renderSlots: () => "",
      onRoll(st) {
        const heldSixes = [0, 1, 2].every((i) => st.held[i]);
        if (!heldSixes) {
          st.feedback = "먼저 6 주사위 3개(노란 추천 테두리)를 모두 클릭해서 고정해보세요!";
          st.feedbackType = "warn";
          return st;
        }
        st.dice = st.dice.map((d, i) => (st.held[i] ? d : [6, 6, 6, 6, 6][i]));
        st.rollsLeft = Math.max(0, st.rollsLeft - 1);
        st.done = true;
        st.feedbackType = "";
        st.feedback = "짜잔! 고정한 6은 그대로 유지되고 나머지가 굴러 YACHT(50점)가 완성됐어요! 🎉";
        return st;
      },
    },
    {
      badge: "STEP 3 / 5",
      heading: "점수를 적을 칸 고르기",
      desc: "다 굴렸으면 반드시 한 칸을 골라 점수를 적습니다. 한 번 적은 칸은 다시 쓸 수 없어요. 2, 3, 4, 5, 6이 나왔다면 어떤 칸이 가장 좋을까요?",
      init() {
        return {
          dice: [2, 3, 4, 5, 6],
          held: [false, false, false, false, false],
          rollsLeft: 0,
          done: false,
          picked: "",
          slots: [
            { id: "choice", label: "Choice", pts: 20 },
            { id: "small_straight", label: "S. Straight", pts: 15 },
            { id: "large_straight", label: "L. Straight", pts: 30, best: true },
            { id: "full_house", label: "Full House", pts: 0 },
          ],
          feedback: "",
        };
      },
      onPick(st, id) {
        st.picked = id;
        if (id === "large_straight") {
          st.done = true;
          st.feedbackType = "";
          st.feedback = "정답! 연속 숫자 5개는 L. Straight로 30점 고정입니다. Choice(20)보다 10점 이득이에요!";
        } else {
          st.feedbackType = "warn";
          st.feedback = "그 칸도 고를 수는 있지만 점수가 더 높은 칸이 있어요. 칸마다 적힌 점수를 비교해 보세요.";
        }
        return st;
      },
    },
    {
      badge: "STEP 4 / 5",
      heading: "상단 보너스(+35점) 노리기",
      desc: "점수표 위쪽 여섯 칸(1-6)은 그 눈의 합을 적습니다. 여섯 칸의 합이 63점 이상이면 보너스 35점을 받아요. 지금 합이 48점이라면 어떤 칸이 좋을까요?",
      init() {
        return {
          dice: [5, 5, 5, 2, 1],
          held: [false, false, false, false, false],
          rollsLeft: 0,
          done: false,
          upperSum: 48,
          picked: "",
          slots: [
            { id: "fives", label: "Fives (5) · 상단", pts: 15, best: true },
            { id: "choice", label: "Choice · 하단", pts: 18 },
          ],
          feedback: "",
        };
      },
      onPick(st, id) {
        st.picked = id;
        if (id === "fives") {
          st.upperSum = 63;
          st.done = true;
          st.feedbackType = "";
          st.feedback = "완벽해요! Choice(18)보다 3점 적어 보여도, 48 + 15 = 63점이 되어 보너스 +35점(실제 +50점 효과!)을 획득했습니다!";
        } else {
          st.feedbackType = "warn";
          st.feedback = "Choice는 당장 18점이지만, 상단 합계가 48점에 머물러 보너스 +35점이 멀어져요.";
        }
        return st;
      },
    },
    {
      badge: "STEP 5 / 5",
      heading: "맞는 칸이 없으면 0점을 적어요",
      desc: "차례마다 반드시 한 칸을 채워야 해서, 맞는 칸이 없어도 건너뛸 수 없습니다. 이럴 땐 한 칸에 0점을 적어야 해요. 남은 칸이 아래 넷뿐이라면 어디를 버리는 게 가장 덜 아까울까요?",
      init() {
        return {
          dice: [2, 2, 3, 4, 6],
          held: [false, false, false, false, false],
          rollsLeft: 0,
          done: false,
          picked: "",
          slots: [
            { id: "aces", label: "Aces (1)", pts: 0, best: true },
            { id: "large_straight", label: "L. Straight", pts: 0 },
            { id: "full_house", label: "Full House", pts: 0 },
            { id: "four_of_a_kind", label: "4 of a Kind", pts: 0 },
          ],
          feedback: "",
        };
      },
      onPick(st, id) {
        st.picked = id;
        if (id === "aces") {
          st.done = true;
          st.feedbackType = "";
          st.feedback = "정확해요! Aces는 최대 5점짜리라 피해가 가장 작습니다. L. Straight(30)·Full House·4K는 아껴두세요! 이제 실전으로 가볼까요?";
        } else {
          st.feedbackType = "warn";
          st.feedback = "그 칸은 나중에 20-30점을 노릴 수 있는 소중한 칸이에요! 최대 점수가 가장 낮은 Aces (1)를 버리는 게 안전합니다.";
        }
        return st;
      },
    },
  ];

  let stepIdx = 0;
  let state = steps[0].init();

  function render() {
    const def = steps[stepIdx];
    const bar = document.getElementById("tut-steps-bar");
    bar.innerHTML = steps
      .map((_, i) => `<div class="tut-dot ${i < stepIdx ? "done" : i === stepIdx ? "active" : ""}"></div>`)
      .join("");

    document.getElementById("tut-step-badge").textContent = def.badge;
    document.getElementById("tut-step-heading").textContent = def.heading;
    document.getElementById("tut-step-desc").textContent = def.desc;

    const tray = document.getElementById("tut-dice-tray");
    tray.innerHTML = state.dice
      .map((val, i) =>
        makeDieHTML(val, {
          idx: i,
          empty: val === 0,
          held: state.held[i],
          suggested: Array.isArray(state.suggested) && state.suggested.includes(i),
          interactive: !!def.canHold && state.rollsLeft > 0,
        })
      )
      .join("");

    const rollBtn = document.getElementById("tut-btn-roll");
    rollBtn.disabled = state.rollsLeft <= 0 || !def.onRoll;
    document.getElementById("tut-rolls-label").textContent = `남은 기회: ${state.rollsLeft}`;

    const sb = document.getElementById("tut-scoreboard");
    if (state.slots) {
      let extra = "";
      if (typeof state.upperSum === "number") {
        extra = `<div class="tut-slot" style="grid-column: 1 / -1; cursor:default; background:#f5f1e6;">
          <span><strong>상단 합계</strong> (63점 달성 시 +35)</span>
          <strong>${state.upperSum} / 63 ${state.upperSum >= 63 ? "🎉 +35!" : ""}</strong>
        </div>`;
      }
      sb.innerHTML =
        extra +
        state.slots
          .map((s) => {
            const picked = state.picked === s.id;
            const cls = ["tut-slot"];
            if (picked && s.best) cls.push("picked");
            return `<button type="button" class="${cls.join(" ")}" data-tut-slot="${s.id}">
              <span><strong>${s.label}</strong></span>
              <strong>${s.pts}점</strong>
            </button>`;
          })
          .join("");
    } else {
      sb.innerHTML = "";
    }

    const fb = document.getElementById("tut-feedback");
    if (state.feedback) {
      fb.textContent = state.feedback;
      fb.className = "tut-feedback" + (state.feedbackType === "warn" ? " warn" : "");
    } else {
      fb.className = "tut-feedback hidden";
    }

    document.getElementById("tut-btn-prev").disabled = stepIdx === 0;
    const nextBtn = document.getElementById("tut-btn-next");
    nextBtn.textContent = stepIdx === steps.length - 1 ? "완료 & 닫기 🎉" : "다음 단계 →";

    tray.querySelectorAll("[data-tut-die]").forEach((btn) => {
      btn.addEventListener("click", () => {
        if (!def.canHold || state.rollsLeft <= 0) return;
        const idx = Number(btn.getAttribute("data-tut-die"));
        state.held[idx] = !state.held[idx];
        window.SoundFX.hold(state.held[idx]);
        render();
      });
    });

    sb.querySelectorAll("[data-tut-slot]").forEach((btn) => {
      btn.addEventListener("click", () => {
        if (!def.onPick) return;
        const id = btn.getAttribute("data-tut-slot");
        state = def.onPick(state, id);
        if (state.done) window.SoundFX.score();
        render();
      });
    });
  }

  function open() {
    stepIdx = 0;
    state = steps[0].init();
    document.getElementById("modal-tutorial").classList.remove("hidden");
    render();
  }

  document.addEventListener("DOMContentLoaded", () => {
    document.getElementById("tut-btn-roll").addEventListener("click", () => {
      const def = steps[stepIdx];
      if (!def.onRoll) return;
      window.SoundFX.roll();
      state = def.onRoll(state);
      render();
    });
    document.getElementById("tut-btn-prev").addEventListener("click", () => {
      if (stepIdx > 0) {
        stepIdx--;
        state = steps[stepIdx].init();
        render();
      }
    });
    document.getElementById("tut-btn-next").addEventListener("click", () => {
      if (stepIdx < steps.length - 1) {
        stepIdx++;
        state = steps[stepIdx].init();
        render();
      } else {
        document.getElementById("modal-tutorial").classList.add("hidden");
      }
    });
  });

  window.Tutorial = { open };
})();
