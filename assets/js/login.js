// ===============================
// LOGIN E-ARSIP RSA
// ===============================

const form = document.getElementById("loginForm");
const btn = document.querySelector(".btn-login");

const toast = document.getElementById("toast");
const toastText = document.getElementById("toastText");

// ===============================
// INGAT SAYA & TAMPILKAN PASSWORD
// ===============================

const usernameInput = document.getElementById("username");
const passwordInput = document.getElementById("password");
const rememberInput = document.getElementById("remember");
const togglePassword = document.getElementById("togglePassword");

const savedUsername = localStorage.getItem("rememberUsername");

if (savedUsername && usernameInput) {

    usernameInput.value = savedUsername;

    if (rememberInput) rememberInput.checked = true;

}

if (togglePassword && passwordInput) {

    togglePassword.addEventListener("click", () => {

        const show = passwordInput.type === "password";

        passwordInput.type = show ? "text" : "password";

        togglePassword.innerHTML = show
            ? '<i class="fa-solid fa-eye-slash"></i>'
            : '<i class="fa-solid fa-eye"></i>';

    });

}

// Jika sudah login
const token = localStorage.getItem("token");

if (token) {
    window.location.href = "/dashboard";
}

// ===============================
// TOAST
// ===============================

function showToast(message) {

    toastText.innerHTML = message;

    toast.classList.add("show");

    setTimeout(() => {

        toast.classList.remove("show");

    }, 3000);

}

// ===============================
// LOGIN
// ===============================

form.addEventListener("submit", async function (e) {

    e.preventDefault();

    const username =
        document.getElementById("username").value.trim();

    const password =
        document.getElementById("password").value.trim();

    if (!username || !password) {

        showToast("Username dan Password wajib diisi");

        return;

    }

    // Tombol Loading

    btn.disabled = true;

    btn.innerHTML = `
        <i class="fa-solid fa-spinner fa-spin"></i>
        Sedang Masuk...
    `;

    try {

        const response = await fetch(
            "/login",
            {
                method: "POST",

                headers: {
                    "Content-Type": "application/json"
                },

                body: JSON.stringify({
                    username,
                    password
                })
            }
        );

        const data = await response.json();
if (response.ok) {

    // Ingat Saya
    if (rememberInput && rememberInput.checked) {
        localStorage.setItem("rememberUsername", username);
    } else {
        localStorage.removeItem("rememberUsername");
    }


    localStorage.setItem(
        "token",
        data.token
    );

    localStorage.setItem(
        "user",
        JSON.stringify(data.user)
    );

    // Simpan role
    localStorage.setItem(
        "role",
        data.user.role
    );

    btn.innerHTML = `
        <i class="fa-solid fa-circle-check"></i>
        Login Berhasil
    `;

    btn.style.background = "#16a34a";

    setTimeout(() => {

        window.location.href = "/dashboard";

    }, 700);

        } else {

            btn.disabled = false;

            btn.innerHTML = `
                <i class="fa-solid fa-right-to-bracket"></i>
                Masuk
            `;

            btn.style.background = "";

            showToast(data.message);

        }

    } catch (err) {

        console.error(err);

        btn.disabled = false;

        btn.innerHTML = `
            <i class="fa-solid fa-right-to-bracket"></i>
            Masuk
        `;

        btn.style.background = "";

        showToast("Tidak dapat terhubung ke server");

    }

});