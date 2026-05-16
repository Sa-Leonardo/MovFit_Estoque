(function () {
  if (window.bootstrap) return;

  class Modal {
    constructor(element) {
      this.element = element;
    }

    show() {
      this.element.classList.add("show");
      this.element.style.display = "block";
      this.element.removeAttribute("aria-hidden");
      document.body.classList.add("modal-open");
      this.backdrop = document.createElement("div");
      this.backdrop.className = "modal-backdrop fade show";
      document.body.appendChild(this.backdrop);
    }

    hide() {
      this.element.classList.remove("show");
      this.element.style.display = "none";
      this.element.setAttribute("aria-hidden", "true");
      document.body.classList.remove("modal-open");
      document.querySelectorAll(".modal-backdrop").forEach(item => item.remove());
    }

    static getOrCreateInstance(element) {
      if (!element.__fallbackModal) element.__fallbackModal = new Modal(element);
      return element.__fallbackModal;
    }
  }

  class Toast {
    constructor(element, options = {}) {
      this.element = element;
      this.options = options;
    }

    show() {
      this.element.classList.add("show");
      setTimeout(() => this.hide(), this.options.delay || 3000);
    }

    hide() {
      this.element.classList.remove("show");
      this.element.dispatchEvent(new Event("hidden.bs.toast"));
    }

    static getOrCreateInstance(element, options = {}) {
      if (!element.__fallbackToast) element.__fallbackToast = new Toast(element, options);
      return element.__fallbackToast;
    }
  }

  document.addEventListener("click", event => {
    const close = event.target.closest("[data-bs-dismiss='modal'], [data-bs-dismiss='toast']");
    if (close) {
      const modal = close.closest(".modal");
      const toast = close.closest(".toast");
      if (modal) Modal.getOrCreateInstance(modal).hide();
      if (toast) Toast.getOrCreateInstance(toast).hide();
    }

    const trigger = event.target.closest("[data-bs-toggle='modal']");
    if (trigger) {
      const target = document.querySelector(trigger.getAttribute("data-bs-target"));
      if (target) Modal.getOrCreateInstance(target).show();
    }
  });

  window.bootstrap = { Modal, Toast };
})();
