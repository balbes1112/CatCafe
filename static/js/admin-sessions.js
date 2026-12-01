
const adminSessionsList = document.getElementById("admin-sessions-list");
const adminSessionsMessage = document.getElementById("admin-sessions-message");

const sessionModal = document.getElementById("session-modal");
const sessionForm = document.getElementById("session-form");
const sessionFormError = document.getElementById("session-form-error");

let editingSession = null;
let sessionRequest = 0;

// Загрузка сеансов

async function loadAdminSessions() {
    const request = ++sessionRequest;

    try {
        const sessions = await apiRequest("/sessions");

        if (request !== sessionRequest) {
            return;
        }

        adminSessionsList.replaceChildren();

        adminSessionsMessage.hidden = sessions.length !== 0;
        adminSessionsMessage.textContent =
            sessions.length === 0 ? "Сеансы пока не добавлены." : "";

        sessions.forEach(session => {
            adminSessionsList.appendChild(createSessionRow(session));
        });

    } catch (error) {
        if (request !== sessionRequest) {
            return;
        }

        adminSessionsMessage.hidden = false;
        adminSessionsMessage.textContent = error.message;
    }
}

// Создание строки таблицы

function createSessionRow(session) {
    const row = document.createElement("tr");

    const values = [
        new Date(session.starts_at).toLocaleString("ru-RU", {
            dateStyle: "short",
            timeStyle: "short"
        }),
        `${session.duration_minutes} мин.`,
        session.capacity,
        session.available_places,
        `${session.price_rub} ₽`
    ];

    values.forEach(value => {
        const cell = document.createElement("td");
        cell.textContent = value;
        row.appendChild(cell);
    });

    const actions = document.createElement("td");

    actions.innerHTML = `
        <div class="admin-actions">
            <button class="table-button">Изменить</button>
            <button class="table-button delete-button">Удалить</button>
        </div>
    `;

    const buttons = actions.querySelectorAll("button");

    buttons[0].addEventListener("click", () => {
        openSessionModal(session);
    });

    buttons[1].addEventListener("click", () => {
        deleteSession(session);
    });

    row.appendChild(actions);

    return row;
}

// Преобразование даты для поля datetime-local

function formatLocalDate(value) {
    const date = new Date(value);

    date.setMinutes(date.getMinutes() - date.getTimezoneOffset());

    return date.toISOString().slice(0, 16);
}

// Открытие формы

function openSessionModal(session = null) {
    sessionForm.reset();
    sessionFormError.textContent = "";

    editingSession = session;

    document.getElementById("session-modal-title").textContent =
        session ? "Редактирование сеанса" : "Добавление сеанса";

    if (session) {
        document.getElementById("session-start").value =
            formatLocalDate(session.starts_at);

        document.getElementById("session-duration").value =
            session.duration_minutes;

        document.getElementById("session-capacity").value =
            session.capacity;

        document.getElementById("session-price").value =
            session.price_rub;
    }

    sessionModal.showModal();
}

document.getElementById("add-session").addEventListener("click", () => {
    openSessionModal();
});

document.getElementById("session-modal-close").addEventListener("click", () => {
    sessionModal.close();
});

// Добавление и редактирование

sessionForm.addEventListener("submit", async event => {
    event.preventDefault();

    sessionFormError.textContent = "";

    const button = sessionForm.querySelector('button[type="submit"]');
    button.disabled = true;

    const start = document.getElementById("session-start").value;

    try {
        const data = {
            duration_minutes: Number(
                document.getElementById("session-duration").value
            ),
            capacity: Number(
                document.getElementById("session-capacity").value
            ),
            price_rub: Number(
                document.getElementById("session-price").value
            )
        };

        if (!editingSession ||
            start !== formatLocalDate(editingSession.starts_at)) {

            data.starts_at = new Date(start).toISOString();
        }

        const url = editingSession
            ? `/sessions/${editingSession.id}`
            : "/sessions";

        await apiRequest(url, {
            method: editingSession ? "PATCH" : "POST",
            body: JSON.stringify(data)
        });

        sessionModal.close();

        if (authenticatedUser?.role === "admin") {
            await loadAdminSessions();
        }

    } catch (error) {
        sessionFormError.textContent = error.message;
    } finally {
        button.disabled = false;
    }
});

// Удаление сеанса

async function deleteSession(session) {
    if (!confirm("Удалить выбранный сеанс?")) {
        return;
    }

    try {
        await apiRequest(`/sessions/${session.id}`, {
            method: "DELETE"
        });

        if (authenticatedUser?.role === "admin") {
            await loadAdminSessions();
        }

    } catch (error) {
        adminSessionsMessage.hidden = false;
        adminSessionsMessage.textContent = error.message;
    }
}

// Загрузка при открытии раздела

document.querySelector('[data-tab="sessions"]')
    .addEventListener("click", () => {
        if (authenticatedUser?.role === "admin") {
            loadAdminSessions();
        }
    });

// Обновление при изменении авторизации

document.addEventListener("auth-changed", event => {
    sessionRequest++;

    if (event.detail?.role !== "admin") {
        adminSessionsList.replaceChildren();
        adminSessionsMessage.hidden = true;
        sessionModal.close();
        return;
    }

    if (!document.getElementById("admin-sessions").hidden) {
        loadAdminSessions();
    }
});
