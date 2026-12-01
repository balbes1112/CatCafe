
const adminBookingsList = document.getElementById("admin-bookings-list");
const adminBookingsMessage = document.getElementById("admin-bookings-message");

let bookingAdminRequest = 0;

function formatBookingDate(value) {
    return new Date(value).toLocaleString("ru-RU", {
        dateStyle: "short",
        timeStyle: "short"
    });
}

async function loadAdminBookings() {
    const request = ++bookingAdminRequest;

    adminBookingsList.replaceChildren();
    adminBookingsMessage.hidden = true;

    try {
        const bookings = await apiRequest("/admin/bookings");

        if (request !== bookingAdminRequest) {
            return;
        }

        if (bookings.length === 0) {
            adminBookingsMessage.hidden = false;
            adminBookingsMessage.textContent = "Бронирований пока нет.";
            return;
        }

        bookings.forEach(booking => {
            const row = document.createElement("tr");

            const values = [
                booking.id,
                booking.username,
                formatBookingDate(booking.starts_at),
                formatBookingDate(booking.created_at)
            ];

            values.forEach(value => {
                const cell = document.createElement("td");
                cell.textContent = value;
                row.appendChild(cell);
            });

            adminBookingsList.appendChild(row);
        });

    } catch (error) {
        if (request !== bookingAdminRequest) {
            return;
        }

        adminBookingsMessage.hidden = false;
        adminBookingsMessage.textContent = error.message;
    }
}

document.querySelector('[data-tab="bookings"]')
    .addEventListener("click", () => {
        if (authenticatedUser?.role === "admin") {
            loadAdminBookings();
        }
    });

document.addEventListener("auth-changed", event => {
    bookingAdminRequest++;

    if (event.detail?.role !== "admin") {
        adminBookingsList.replaceChildren();
        adminBookingsMessage.hidden = true;
        return;
    }

    if (!document.getElementById("admin-bookings").hidden) {
        loadAdminBookings();
    }
});
