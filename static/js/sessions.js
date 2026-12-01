
const sessionsList = document.getElementById("sessions-list");
const sessionsMessage = document.getElementById("sessions-message");

function showSessionMessage(message, type = "") {
    sessionsMessage.hidden = false;
    sessionsMessage.textContent = message;
    sessionsMessage.className = "page-message";

    if (type) {
        sessionsMessage.classList.add(`message-${type}`);
    }
}

function createSessionCard(session) {
    const card = document.createElement("article");
    card.className = "session-card";

    const date = new Date(session.starts_at);

    card.innerHTML = `
        <div class="session-date">
            <span class="session-day"></span>
            <span class="session-month"></span>
        </div>

        <div class="session-info">
            <h2></h2>
            <p></p>
        </div>

        <div class="session-price"></div>

        <button class="button">Записаться</button>
    `;

    card.querySelector(".session-day").textContent =
        date.getDate();

    card.querySelector(".session-month").textContent =
        date.toLocaleDateString("ru-RU", {
            day: "numeric",
            month: "long"
        }).replace(/^\d+\s*/, "");

    const time = date.toLocaleTimeString("ru-RU", {
        hour: "2-digit",
        minute: "2-digit"
    });

    card.querySelector("h2").textContent =
        `${time} | ${session.duration_minutes} мин.`;

    card.querySelector(".session-info p").textContent =
        `Свободно мест: ${session.available_places} из ${session.capacity}`;

    card.querySelector(".session-price").textContent =
        `${session.price_rub} ₽`;

    const button = card.querySelector("button");

    if (session.available_places <= 0) {
        button.disabled = true;
        button.textContent = "Нет мест";
    }

    button.addEventListener("click", () => {
        bookSession(session.id, button);
    });

    return card;
}

async function loadSessions() {
    try {
        const sessions = await apiRequest("/sessions");

        sessionsList.replaceChildren();

        const upcoming = sessions.filter(session =>
            new Date(session.starts_at) > new Date()
        );

        if (upcoming.length === 0) {
            showSessionMessage("Пока нет предстоящих сеансов.");
            return;
        }

        sessionsMessage.hidden = true;

        upcoming.forEach(session => {
            sessionsList.appendChild(createSessionCard(session));
        });

    } catch (error) {
        showSessionMessage(error.message, "error");
    }
}

async function bookSession(sessionId, button) {
    if (!sessionStorage.getItem("token")) {
        loginButton.click();
        return;
    }

    button.disabled = true;

    try {
        await apiRequest("/bookings", {
            method: "POST",
            body: JSON.stringify({
                session_id: sessionId
            })
        });

        await loadSessions();

        showSessionMessage(
            "Посещение успешно забронировано!",
            "success"
        );

    } catch (error) {
        showSessionMessage(error.message, "error");

        if (error.status === 401) {
            sessionStorage.removeItem("token");
            updateAuthHeader(null);
            loginButton.click();
        }
    } finally {
        button.disabled = false;
    }
}

loadSessions();