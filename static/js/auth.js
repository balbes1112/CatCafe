
const authModal = document.getElementById("auth-modal");
const authForm = document.getElementById("auth-form");
const authTitle = document.getElementById("auth-title");
const authSubmit = document.getElementById("auth-submit");
const authSwitch = document.getElementById("auth-switch");
const authError = document.getElementById("auth-error");

const loginButton = document.getElementById("login-button");
const logoutButton = document.getElementById("logout-button");
const currentUser = document.getElementById("current-user");

const usernameInput = document.getElementById("username");
const passwordInput = document.getElementById("password");

let isRegistration = false;

// Общая функция для запросов к серверу

async function apiRequest(url, options = {}) {
    const headers = {
        ...options.headers
    };

    const token = sessionStorage.getItem("token");

    if (token) {
        headers.Authorization = `Bearer ${token}`;
    }

    if (options.body) {
        headers["Content-Type"] = "application/json";
    }

    const response = await fetch(url, {
        ...options,
        headers
    });

    if (!response.ok) {
        const message = await response.text();
        const error = new Error(message.trim());
        error.status = response.status;
        throw error;
    }

    if (response.status === 204) {
        return null;
    }

    return response.json();
}

// Переключение между входом и регистрацией

function setAuthMode(registration) {
    isRegistration = registration;

    authTitle.textContent = registration ? "Регистрация" : "Вход";

    authSubmit.textContent = registration
        ? "Зарегистрироваться"
        : "Войти";

    authSwitch.textContent = registration
        ? "Уже есть аккаунт? Войти"
        : "Нет аккаунта? Зарегистрироваться";

    passwordInput.autocomplete = registration
        ? "new-password"
        : "current-password";

    authError.textContent = "";
}

// Открытие и закрытие окна

loginButton.addEventListener("click", () => {
    authForm.reset();
    setAuthMode(false);
    authModal.showModal();
});

document.getElementById("modal-close").addEventListener("click", () => {
    authModal.close();
});

authSwitch.addEventListener("click", () => {
    setAuthMode(!isRegistration);
    passwordInput.value = "";
});

// Ссылка на административную панель

const adminLink = document.createElement("a");

adminLink.href = "/admin.html";
adminLink.textContent = "Админ-панель";
adminLink.hidden = true;

document.querySelector(".navigation").appendChild(adminLink);

// Обновление шапки сайта

let authenticatedUser = null;


function updateAuthHeader(user) {
    authenticatedUser = user;

    loginButton.hidden = Boolean(user);
    logoutButton.hidden = !user;
    currentUser.hidden = !user;

    currentUser.textContent = user ? user.username : "";

    adminLink.hidden = !user || user.role !== "admin";

    document.dispatchEvent(new CustomEvent("auth-changed", {
        detail: user
    }));
}


// Регистрация и вход

authForm.addEventListener("submit", async (event) => {
    event.preventDefault();

    authError.textContent = "";
    authSubmit.disabled = true;
    authSwitch.disabled = true;

    const data = {
        username: usernameInput.value.trim(),
        password: passwordInput.value
    };

    try {
        if (isRegistration) {
            await apiRequest("/auth/register", {
                method: "POST",
                body: JSON.stringify(data)
            });

            setAuthMode(false);
            passwordInput.value = "";

            authError.textContent =
                "Регистрация успешна. Теперь войдите.";

            return;
        }

        const result = await apiRequest("/auth/login", {
            method: "POST",
            body: JSON.stringify(data)
        });

        sessionStorage.setItem("token", result.token);

        updateAuthHeader(result.user);
        authForm.reset();
        authModal.close();

    } catch (error) {
        authError.textContent = error.message;
    } finally {
        authSubmit.disabled = false;
        authSwitch.disabled = false;
    }
});

// Проверка авторизации при загрузке страницы

async function checkAuth() {
    if (!sessionStorage.getItem("token")) {
        updateAuthHeader(null);
        return;
    }

    try {
        const user = await apiRequest("/auth/me");
        updateAuthHeader(user);
    } catch (error) {
        if (error.status === 401) {
            sessionStorage.removeItem("token");
        }

        updateAuthHeader(null);
    }
}

// Выход из аккаунта

logoutButton.addEventListener("click", () => {
    sessionStorage.removeItem("token");
    updateAuthHeader(null);
});

checkAuth();
