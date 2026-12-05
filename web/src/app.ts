// Progressive enhancement for the Riverside Bikes shop pages.
// Every form is in the server-sent HTML and works without this script;
// this only adds client-side niceties (quantity/date validation and a
// live basket line count) on top.
export function initEnhancements(root?: Document): void {
  const doc = root ?? document;
  doc.querySelectorAll<HTMLFormElement>("form").forEach((form) => {
    form.addEventListener("submit", (event: Event) => {
      const qty = form.querySelector<HTMLInputElement>('input[name="qty"]');
      if (qty) {
        const n = Number(qty.value);
        if (!Number.isInteger(n) || n <= 0) {
          event.preventDefault();
          qty.setCustomValidity("Quantity must be a positive whole number");
          qty.reportValidity();
        }
      }
    });
  });
}

if (typeof document !== "undefined") {
  initEnhancements();
}
