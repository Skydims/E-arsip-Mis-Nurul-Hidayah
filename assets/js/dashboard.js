// ======================================
// AUTH
// ======================================

const token = localStorage.getItem("token");

if (!token) {
    window.location.href = "/";
}

const rawRole = localStorage.getItem("role") || (() => {
    try {
        const u = JSON.parse(localStorage.getItem("user") || "null");
        return u?.role || u?.Role || "";
    } catch (_) {
        return "";
    }
})();
const role = String(rawRole).trim().toLowerCase();

const isAdmin = role === "admin" || role === "administrator";
const userMenu = document.querySelector('a[href="/users"]');

if (isAdmin) {
    if (userMenu && userMenu.parentElement) {
        userMenu.parentElement.style.display = "";
    }
} else {
    // Sembunyikan menu User untuk non-admin
    if (userMenu && userMenu.parentElement) {
        userMenu.parentElement.remove();
    }

    // Sembunyikan menu Log
    const logMenu = document.querySelector('a[href="/logs"]');
    if (logMenu) {
        logMenu.parentElement.style.display = "none";
    }
}

// ======================================
// HELPER
// ======================================

// Ambil nilai pertama yang ada dari beberapa kemungkinan nama field
function pick(obj, keys) {
    if (!obj) return undefined;
    for (const k of keys) {
        if (obj[k] !== undefined && obj[k] !== null) return obj[k];
    }
    return undefined;
}

function escapeHTML(value) {
    return String(value ?? "").replace(/[&<>"']/g, (c) => ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;"
    }[c]));
}

// Tanggal kosong dari backend (Go: 0001-01-01) ditampilkan "-"
function formatDateTime(value) {
    if (!value) return "-";
    const d = new Date(value);
    if (isNaN(d.getTime()) || d.getFullYear() <= 1) return "-";
    return d.toLocaleString("id-ID");
}

function setText(id, value) {
    const el = document.getElementById(id);
    if (el) el.textContent = value;
}

function clearSession() {
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    localStorage.removeItem("role");
}

async function fetchJSON(url) {

    const response = await fetch(url, {
        headers: {
            Authorization: `Bearer ${token}`
        }
    });

    if (response.status === 401) {
        clearSession();
        window.location.href = "/";
        throw new Error("Unauthorized");
    }

    if (!response.ok) {
        throw new Error(url + " -> " + response.status);
    }

    return response.json();
}

// ======================================
// NAMA USER & TANGGAL
// ======================================

try {

    const user = JSON.parse(localStorage.getItem("user") || "null");

    const name =
        user && (user.nama || user.Nama || user.username || user.Username);

    if (name) setText("username", name);

} catch (_) {}

setText(
    "tanggal",
    new Date().toLocaleDateString("id-ID", {
        weekday: "long",
        year: "numeric",
        month: "long",
        day: "numeric",
    })
);

// ======================================
// DASHBOARD
// ======================================

async function loadDashboard() {

    let stats = {};

    try {
        stats = await fetchJSON("/api/dashboard");
    } catch (err) {
        console.log(err);
    }

    let totalUser = pick(stats, [
        "total_user", "total_users", "TotalUser", "totalUser"
    ]);

    let totalDokumen = pick(stats, [
        "total_dokumen", "total_documents", "total_document",
        "TotalDokumen", "totalDokumen"
    ]);

    let encrypt = pick(stats, [
        "total_terenkripsi", "total_encrypt", "total_encrypted",
        "TotalTerenkripsi", "totalTerenkripsi", "terenkripsi"
    ]);

    let decrypt = pick(stats, [
        "total_terdekripsi", "total_decrypt", "total_decrypted",
        "TotalTerdekripsi", "totalTerdekripsi", "terdekripsi"
    ]);

    // Jika API /dashboard tidak mengirim angka dokumen,
    // hitung dari daftar dokumen (sama seperti halaman Dokumen)
    if (
        totalDokumen === undefined ||
        encrypt === undefined ||
        decrypt === undefined
    ) {

        try {

            const docs = await fetchJSON("/api/documents");

            if (Array.isArray(docs)) {

                const count = (status) =>
                    docs.filter(
                        (d) => String(d.status || "").toLowerCase() === status
                    ).length;

                if (totalDokumen === undefined) totalDokumen = docs.length;
                if (encrypt === undefined) encrypt = count("terenkripsi");
                if (decrypt === undefined) decrypt = count("terdekripsi");
            }

        } catch (err) {
            console.log(err);
        }
    }

    setText("totalUser", totalUser ?? 0);
    setText("totalDokumen", totalDokumen ?? 0);
    setText("totalEncrypt", encrypt ?? 0);
    setText("totalDecrypt", decrypt ?? 0);

    createChart(Number(encrypt) || 0, Number(decrypt) || 0);
}

loadDashboard();

// ======================================
// LOAD LOGS
// ======================================

async function loadLogs() {

    const recent = document.getElementById("recentLogs");

    if (!recent) return;

    try {

        const logs = await fetchJSON("/api/logs");

        if (!Array.isArray(logs) || logs.length === 0) {
            recent.innerHTML = "<li>Belum ada aktivitas.</li>";
            return;
        }

        recent.innerHTML = logs.slice(0, 5).map((log) => {

            const aktivitas =
                pick(log, ["Aktivitas", "aktivitas", "Activity", "activity"]) || "-";

            const waktu = formatDateTime(
                pick(log, ["CreatedAt", "created_at", "createdAt"])
            );

            return `
                <li>
                    <b>${escapeHTML(aktivitas)}</b>
                    <small>${waktu}</small>
                </li>
            `;

        }).join("");

    } catch (err) {

        console.log(err);

        recent.innerHTML = "<li>Aktivitas belum dapat dimuat.</li>";
    }
}

loadLogs();

// ======================================
// CHART
// ======================================

let chartDokumen = null;

function createChart(encrypt, decrypt) {

    const canvas = document.getElementById("chartDokumen");

    if (!canvas || typeof Chart === "undefined") return;

    // tinggi tetap supaya grafik tidak membesar mengikuti lebar panel
    canvas.parentElement.style.position = "relative";
    canvas.parentElement.style.height = "320px";

    if (chartDokumen) chartDokumen.destroy();

    const empty = encrypt + decrypt === 0;

    chartDokumen = new Chart(canvas, {

        type: "doughnut",

        data: {
            labels: empty
                ? ["Belum ada data"]
                : ["Terenkripsi", "Terdekripsi"],

            datasets: [{
                data: empty ? [1] : [encrypt, decrypt],
                backgroundColor: empty
                    ? ["#e2e8f0"]
                    : ["#f59e0b", "#ef4444"],
                borderWidth: 0
            }]
        },

        options: {
            responsive: true,
            maintainAspectRatio: false,
            cutout: "68%",

            plugins: {
                legend: {
                    position: "bottom",
                    labels: {
                        usePointStyle: true,
                        padding: 18
                    }
                },
                tooltip: {
                    enabled: !empty
                }
            }
        }
    });
}

// ======================================
// LOGOUT
// ======================================

document
    .getElementById("logoutBtn")
    .addEventListener("click", () => {

        if (confirm("Logout ?")) {

            clearSession();

            window.location.href = "/";
        }

    });