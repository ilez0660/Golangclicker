const Counter = {
  count: 0,
  pending: 0,
  FLUSH_EVERY: 10,
  flushing: false,
  els: {},

  init() {
    this.els = {
      page: document.getElementById("counterPage"),
      user: document.getElementById("userInfo"),
      value: document.getElementById("counterValue"),
      button: document.getElementById("counterBtn"),
      logout: document.getElementById("logoutBtn"),
    };

    this.els.button.addEventListener("click", () => this.handleClick());
    this.els.logout.addEventListener("click", () => this.handleLogout());

    window.addEventListener("beforeunload", () => this.flushOnUnload());

    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "hidden") {
        this.flushOnUnload();
      }
    });

    window.addEventListener("pagehide", () => this.flushOnUnload());
  },

  async open(user) {
    this.els.user.textContent = user.full_name || user.email;

    try {
      const data = await API.getCount();
      this.count = data.click ?? 0;
    } catch (err) {
      console.error("Не удалось загрузить счётчик:", err);
      this.count = 0;
    }

    this.pending = 0;
    this.render();
  },

  render() {
    this.els.value.textContent = String(this.count);
  },

  handleClick() {
    this.count += 1;
    this.pending += 1;

    console.log("Click:", this.count, "Pending:", this.pending);

    this.render();

    if (this.pending >= this.FLUSH_EVERY) {
        console.log("Flush triggered");
        this.flush();
    }
  },

  async flush() {
    if (this.pending === 0 || this.flushing) {
        console.log("Flush skipped:", {
            pending: this.pending,
            flushing: this.flushing,
        });
        return;
    }

    this.flushing = true;

    const pending = this.pending;
    this.pending = 0;

    const click = this.count;

    console.log("Sending counter:", click);

    try {
        await API.setCounter(click);
        console.log("Counter saved:", click);
    } catch (err) {
        this.pending += pending;
        console.error("Failed to save counter:", err);
    } finally {
        this.flushing = false;

        if (this.pending >= this.FLUSH_EVERY) {
            this.flush();
        }
    }
  },

  flushOnUnload() {
    if (this.pending === 0) return;

    const pending = this.pending;
    this.pending = 0;

    API.saveCounterOnUnload(this.count).catch((err) => {
        this.pending += pending;
        console.error("Failed to save counter on unload:", err);
    });
  },
  async handleLogout() {
    await this.flush();
    await Auth.logout();
  },
};
