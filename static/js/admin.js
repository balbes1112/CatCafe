
const adminContent = document.getElementById("admin-content");
const adminDenied = document.getElementById("admin-denied");

const adminCatsList = document.getElementById("admin-cats-list");
const adminCatsMessage = document.getElementById("admin-cats-message");

const catModal = document.getElementById("cat-modal");
const catForm = document.getElementById("cat-form");
const catFormError = document.getElementById("cat-form-error");

let editingCatId = null;
let adminRequest = 0;

// Переключение разделов

document.querySelectorAll(".admin-tab").forEach(button => {
    button.addEventListener("click", () => {
        document.querySelectorAll(".admin-tab").forEach(tab => {
            tab.classList.remove("active");
        });

        document.querySelectorAll(".admin-section").forEach(section => {
            section.hidden = true;
        });

        button.classList.add("active");

        document.getElementById(
            `admin-${button.dataset.tab}`
        ).hidden = false;
    });
});

// Проверка доступа

function checkAdmin(user) {
    const allowed = user && user.role === "admin";

    adminContent.hidden = !allowed;
    adminDenied.hidden = Boolean(allowed);

    adminRequest++;

    if (allowed) {
        loadAdminCats();
    } else {
        adminCatsList.replaceChildren();
        adminCatsMessage.textContent = "";
        catModal.close();
    }
}

document.addEventListener("auth-changed", event => {
    checkAdmin(event.detail);
});

// Загрузка котиков

async function loadAdminCats() {
    const request = ++adminRequest;

    try {
        const cats = await apiRequest("/cats");

        if (request !== adminRequest) {
            return;
        }

        adminCatsList.replaceChildren();

        adminCatsMessage.textContent =
            cats.length === 0 ? "Котики пока не добавлены." : "";

        adminCatsMessage.hidden = cats.length !== 0;

        cats.forEach(cat => {
            adminCatsList.appendChild(createCatRow(cat));
        });

    } catch (error) {
        if (request !== adminRequest) {
            return;
        }

        adminCatsMessage.hidden = false;
        adminCatsMessage.textContent = error.message;
    }
}

// Создание строки таблицы

function createCatRow(cat) {
    const row = document.createElement("tr");

    const values = [
        cat.name,
        cat.age,
        cat.breed || "Не указана",
        cat.available ? "Ждёт гостей" : "Отдыхает"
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
        openCatModal(cat);
    });

    buttons[1].addEventListener("click", () => {
        deleteCat(cat);
    });

    row.appendChild(actions);

    return row;
}

// Открытие формы

function openCatModal(cat = null) {
    catForm.reset();
    catFormError.textContent = "";

    editingCatId = cat ? cat.id : null;

    document.getElementById("cat-modal-title").textContent =
        cat ? "Редактирование котика" : "Добавление котика";

    if (cat) {
        document.getElementById("cat-name").value = cat.name;
        document.getElementById("cat-age").value = cat.age;
        document.getElementById("cat-breed").value = cat.breed;
        document.getElementById("cat-description").value = cat.description;
        document.getElementById("cat-photo").value = cat.photo_url;
        document.getElementById("cat-available").value = String(cat.available);
    }

    catModal.showModal();
}

document.getElementById("add-cat").addEventListener("click", () => {
    openCatModal();
});

document.getElementById("cat-modal-close").addEventListener("click", () => {
    catModal.close();
});

// Добавление и редактирование

catForm.addEventListener("submit", async event => {
    event.preventDefault();

    catFormError.textContent = "";

    const button = catForm.querySelector('button[type="submit"]');
    button.disabled = true;

    const data = {
        name: document.getElementById("cat-name").value.trim(),
        age: Number(document.getElementById("cat-age").value),
        breed: document.getElementById("cat-breed").value.trim(),
        description: document.getElementById("cat-description").value.trim(),
        photo_url: document.getElementById("cat-photo").value.trim(),
        available: document.getElementById("cat-available").value === "true"
    };

    try {
        const url = editingCatId
            ? `/cats/${editingCatId}`
            : "/cats";

        await apiRequest(url, {
            method: editingCatId ? "PATCH" : "POST",
            body: JSON.stringify(data)
        });

        catModal.close();

        if (authenticatedUser?.role === "admin") {
            await loadAdminCats();
        }

    } catch (error) {
        catFormError.textContent = error.message;
    } finally {
        button.disabled = false;
    }
});

// Удаление котика

async function deleteCat(cat) {
    if (!confirm(`Удалить котика ${cat.name}?`)) {
        return;
    }

    try {
        await apiRequest(`/cats/${cat.id}`, {
            method: "DELETE"
        });

        if (authenticatedUser?.role === "admin") {
            await loadAdminCats();
        }

    } catch (error) {
        adminCatsMessage.hidden = false;
        adminCatsMessage.textContent = error.message;
    }
}

adminLink.classList.add("active");

checkAdmin(authenticatedUser);
