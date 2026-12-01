
const profileGreeting = document.getElementById("profile-greeting");
const profileGuest = document.getElementById("profile-guest");
const profileContent = document.getElementById("profile-content");

const bookingsList = document.getElementById("bookings-list");
const bookingsMessage = document.getElementById("bookings-message");

const emptyBookings = document.getElementById("empty-bookings");

let profileRequest = 0;

document.getElementById("profile-login").addEventListener("click", () => {
    loginButton.click();
});

function showBookingMessage(message, type = "") {
    bookingsMessage.textContent = message;
    bookingsMessage.className = "page-message";
    bookingsMessage.hidden = !message;

    if (type) {
        bookingsMessage.classList.add(`message-${type}`);
    }
}

function createBookingCard(booking, session) {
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
            <span class="booking-status">Забронировано</span>
        </div>

        <button class="button button-outline">
            Отменить запись
        </button>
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
        `Посещение в ${time}`;

    card.querySelector(".session-info p").textContent =
        `${session.duration_minutes} мин. | ${session.price_rub} ₽`;

    const button = card.querySelector("button");

    button.addEventListener("click", () => {
        cancelBooking(booking.id, button);
    });

    return card;
}

async function loadBookings(user, message = "") {
    const request = ++profileRequest;

    bookingsList.replaceChildren();
    emptyBookings.hidden = true;
    showBookingMessage("");

    profileGuest.hidden = Boolean(user);
    profileContent.hidden = !user || user.role !== "client";

    if (!user) {
        profileGreeting.textContent = "Ваши бронирования";
        return;
    }

    profileGreeting.textContent =
        `Добро пожаловать, ${user.username}!`;

    if (user.role === "admin") {
        profileGreeting.textContent =
            "Для управления данными перейдите в админ-панель.";
        return;
    }

    try {
        const [bookings, sessions] = await Promise.all([
            apiRequest("/bookings"),
            apiRequest("/sessions")
        ]);

        if (request !== profileRequest) {
            return;
        }

        if (bookings.length === 0) {
            emptyBookings.hidden = false;
            showBookingMessage(message, message ? "success" : "");
            return;
        }

        bookings.forEach(booking => {
            const session = sessions.find(
                item => item.id === booking.session_id
            );

            if (session) {
                bookingsList.appendChild(
                    createBookingCard(booking, session)
                );
            }
        });

        showBookingMessage(message, message ? "success" : "");

    } catch (error) {
        if (request !== profileRequest) {
            return;
        }

        if (error.status === 401) {
            sessionStorage.removeItem("token");
            updateAuthHeader(null);
            return;
        }

        showBookingMessage(error.message, "error");
    }
}

async function cancelBooking(id, button) {
    if (!confirm("Вы действительно хотите отменить бронирование?")) {
        return;
    }

    const token = sessionStorage.getItem("token");

    button.disabled = true;

    try {
        await apiRequest(`/bookings/${id}`, {
            method: "DELETE"
        });

        if (token === sessionStorage.getItem("token")) {
            await loadBookings(
                authenticatedUser,
                "Бронирование успешно отменено."
            );
        }

    } catch (error) {
        if (token !== sessionStorage.getItem("token")) {
            return;
        }

        if (error.status === 401) {
            sessionStorage.removeItem("token");
            updateAuthHeader(null);
        } else {
            showBookingMessage(error.message, "error");
        }
    } finally {
        button.disabled = false;
    }
}

document.addEventListener("auth-changed", event => {
    loadBookings(event.detail);
});

if (authenticatedUser || !sessionStorage.getItem("token")) {
    loadBookings(authenticatedUser);
}
