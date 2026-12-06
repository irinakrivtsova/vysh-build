const form = document.querySelector("form");
const input = document.getElementById("artifact");
const card = document.getElementById("report");
const message = document.getElementById("message");
const dateFormat = new Intl.DateTimeFormat("ru-RU", {
  dateStyle: "long", timeStyle: "long"
});
const reasons = new Map([
  ["Artifact is not empty", "Файл содержит данные."],
  ["Artifact is empty", "Файл пуст. Для успешной проверки нужен хотя бы один байт."]
]);
const errors = new Map([
  [400, "Проверьте идентификатор артефакта."],
  [404, "Отчёт не найден. Проверьте ID или попробуйте позже."],
  [503, "Сервис проверки временно недоступен. Попробуйте позже."],
  [504, "Сервис проверки не ответил вовремя. Повторите запрос."]
]);
let currentRequest;

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  currentRequest?.abort();
  const request = new AbortController();
  currentRequest = request;
  card.hidden = true;
  message.removeAttribute("data-error");
  message.textContent = "Загружаем отчёт…";

  try {
    const id = input.value.trim();
    if (!id.startsWith("artifact-")) throw new Error(errors.get(400));
    const response = await fetch("/submissions/" + encodeURIComponent(id) + "/report", {
      signal: request.signal
    });
    if (!response.ok) {
      throw new Error(errors.get(response.status) || "Не удалось получить отчёт. Повторите запрос.");
    }
    const report = await response.json();
    if (request.signal.aborted) return;
    const passed = report.status === "passed";
    if (!passed && report.status !== "failed") throw new Error("Неизвестный статус проверки.");
    const outcome = passed ? "Проверка пройдена" : "Проверка не пройдена";
    const checked = document.getElementById("checked");
    checked.textContent = dateFormat.format(new Date(report.checked_at));
    checked.dateTime = report.checked_at;
    card.dataset.status = report.status;
    document.getElementById("icon").textContent = passed ? "✓" : "×";
    document.getElementById("outcome").textContent = outcome;
    document.getElementById("reason").textContent = reasons.get(report.reason) || report.reason;
    document.getElementById("assignment").textContent = report.assignment_id;
    document.getElementById("report-id").textContent = report.artifact_id;
    message.textContent = "";
    card.hidden = false;
    document.getElementById("outcome").focus();
  } catch (error) {
    if (request.signal.aborted) return;
    message.dataset.error = "";
    message.textContent = error instanceof TypeError ? "Не удалось связаться с Gateway." : error.message;
  }
});
