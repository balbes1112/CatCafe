
const catsList = document.getElementById("cats-list");
const catsMessage = document.getElementById("cats-message");

function createCatCard(cat) {
    const card = document.createElement("article");
    card.className = "cat-card";

    card.innerHTML = `
        <div class="cat-photo">
            <span>Фотография пока отсутствует</span>
            <img hidden>
        </div>

        <div class="cat-info">
            <h2></h2>
            <p class="cat-details"></p>
            <p class="cat-description"></p>
            <span class="cat-status"></span>
        </div>
    `;

    card.querySelector("h2").textContent = cat.name;

    card.querySelector(".cat-details").textContent =
        `Возраст: ${cat.age} | ${cat.breed || "Порода не указана"}`;

    card.querySelector(".cat-description").textContent =
        cat.description || "Описание пока отсутствует";

    const status = card.querySelector(".cat-status");

    status.textContent = cat.available
        ? "Ждёт гостей"
        : "Отдыхает";

    status.classList.toggle("unavailable", !cat.available);

    if (cat.photo_url) {
        const image = card.querySelector("img");
        const placeholder = card.querySelector(".cat-photo span");

        image.alt = cat.name;

        image.addEventListener("load", () => {
            image.hidden = false;
            placeholder.hidden = true;
        });

        image.addEventListener("error", () => {
            image.hidden = true;
            placeholder.hidden = false;
        });

        image.src = cat.photo_url;
    }

    return card;
}

async function loadCats() {
    try {
        const cats = await apiRequest("/cats");

        catsList.replaceChildren();

        if (cats.length === 0) {
            catsMessage.textContent = "Пока нет котиков.";
            return;
        }

        catsMessage.hidden = true;

        cats.forEach(cat => {
            catsList.appendChild(createCatCard(cat));
        });

    } catch (error) {
        catsMessage.hidden = false;
        catsMessage.textContent = error.message;
    }
}

loadCats();
