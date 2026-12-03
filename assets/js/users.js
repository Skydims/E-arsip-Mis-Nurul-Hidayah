// ======================================================
// E-ARSIP RSA
// USERS.JS
// ======================================================

// ===========================================
// AUTH
// ===========================================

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

const normalizedRole = String(rawRole).trim().toLowerCase();
const isAdmin = normalizedRole === "admin" || normalizedRole === "administrator";

if (!isAdmin) {
  window.location.href = "/dashboard";
}
// ===========================================
// GLOBAL
// ===========================================

let users = [];

let selectedID = null;

// ===========================================
// HELPER
// ===========================================

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>"']/g, (c) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    '"': "&quot;",
    "'": "&#39;",
  }[c]));
}

// Tanggal kosong dari backend (Go: 0001-01-01) ditampilkan "-"
function formatDate(value) {
  if (!value) return "-";

  const d = new Date(value);

  if (isNaN(d.getTime()) || d.getFullYear() <= 1) return "-";

  return d.toLocaleDateString("id-ID");
}


// ===========================================
// ELEMENT
// ===========================================

const table = document.getElementById("userTable");

const totalAdmin = document.getElementById("totalAdmin");

const totalUser = document.getElementById("totalUser");

const toast = document.getElementById("toast");

const toastText = document.getElementById("toastText");

// ===========================================
// TOAST
// ===========================================

function showToast(message, type = "success") {
  toast.className = "toast-custom";

  if (type === "error") {
    toast.classList.add("error");
  }

  if (type === "warning") {
    toast.classList.add("warning");
  }

  toastText.innerHTML = message;

  toast.classList.add("show");

  setTimeout(() => {
    toast.classList.remove("show");
  }, 3000);
}

// ===========================================
// LOAD USER
// ===========================================

async function loadUsers() {
  try {
    const response = await fetch(
      "/api/users",

      {
        headers: {
          Authorization: "Bearer " + token,
        },
      },
    );

    users = await response.json();

    renderTable();

    loadStatistic();
  } catch (err) {
    console.log(err);

    showToast("Gagal mengambil data user", "error");
  }
}

loadUsers();

// ===========================================
// STATISTIK
// ===========================================

function loadStatistic() {
  let admin = 0;

  let user = 0;

  users.forEach((item) => {
    const r = String(item.Role || item.role || "").trim().toLowerCase();
    if (r === "admin" || r === "administrator") {
      admin++;
    } else {
      user++;
    }
  });

  totalAdmin.innerHTML = admin;

  totalUser.innerHTML = user;
}

// ===========================================
// ROLE BADGE
// ===========================================

function roleBadge(role) {
  const r = String(role || "").trim().toLowerCase();
  if (r === "admin" || r === "administrator") {
    return `

        <span class="role-badge role-admin">

        Administrator

        </span>

        `;
  }

  return `

    <span class="role-badge role-user">

    User

    </span>

    `;
}

// ===========================================
// RENDER TABLE
// ===========================================

function renderTable() {
  table.innerHTML = "";

  if (users.length === 0) {
    table.innerHTML = `

        <tr>

        <td colspan="6">

        <div class="empty-data">

        <i class="fa-solid fa-users"></i>

        <h4>

        Belum Ada User

        </h4>

        <p>

        Tambahkan user pertama.

        </p>

        </div>

        </td>

        </tr>

        `;

    return;
  }

  users.forEach((item, index) => {
    table.innerHTML += `

        <tr class="fade-up">

            <td>

                ${index + 1}

            </td>

            <td>

                <div class="user-name">

                    <i class="fa-solid fa-user"></i>

                    ${escapeHTML(item.Nama || item.nama)}

                </div>

            </td>

            <td>

                ${escapeHTML(item.Username || item.username)}

            </td>

            <td>

                ${roleBadge(item.Role || item.role)}

            </td>

            <td>

                ${formatDate(item.CreatedAt || item.created_at)}

            </td>

            <td>

                <div class="action-group">

                    <button

                    class="btn-edit"

                    onclick="editUser(${item.ID || item.id})">

                    <i class="fa-solid fa-pen"></i>

                    Edit

                    </button>

                    <button

                    class="btn-delete"

                    onclick="deleteUser(${item.ID || item.id})">

                    <i class="fa-solid fa-trash"></i>

                    Hapus

                    </button>

                </div>

            </td>

        </tr>

        `;
  });
}

// ===========================================
// SEARCH
// ===========================================

document.getElementById("search").addEventListener(
  "keyup",

  function () {
    const keyword = this.value.toLowerCase();

    const rows = table.querySelectorAll("tr");

    rows.forEach((row) => {
      const text = row.innerText.toLowerCase();

      row.style.display = text.includes(keyword) ? "" : "none";
    });
  },
);

// ===========================================
// MODAL
// ===========================================

const modal = new bootstrap.Modal(document.getElementById("userModal"));

const form = document.getElementById("userForm");

const saveBtn = document.getElementById("saveBtn");

const modalTitle = document.getElementById("modalTitle");

// ===========================================
// CLEAR FORM
// ===========================================

function clearForm() {
  document.getElementById("userID").value = "";

  document.getElementById("nama").value = "";

  document.getElementById("username").value = "";

  document.getElementById("password").value = "";

  document.getElementById("role").value = "User";

  selectedID = null;

  modalTitle.innerHTML = "Tambah User";
}

// ===========================================
// OPEN MODAL TAMBAH
// ===========================================

document.querySelector(".btn-add").addEventListener("click", () => {
  clearForm();
});

// ===========================================
// EDIT USER
// ===========================================

function editUser(id) {
  const item = users.find((u) => (u.ID || u.id) == id);

  if (!item) return;

  selectedID = id;

  modalTitle.innerHTML = "Edit User";

  document.getElementById("userID").value = id;

  document.getElementById("nama").value = item.Nama || item.nama;

  document.getElementById("username").value = item.Username || item.username;

  document.getElementById("password").value = "";

  const r = String(item.Role || item.role || "").trim().toLowerCase();
  document.getElementById("role").value =
    r === "admin" || r === "administrator" ? "Administrator" : "User";

  modal.show();
}

// ===========================================
// SIMPAN USER
// ===========================================

saveBtn.addEventListener(
  "click",

  async () => {
    const nama = document.getElementById("nama").value.trim();

    const username = document.getElementById("username").value.trim();

    const password = document.getElementById("password").value;

    const role = document.getElementById("role").value;

    if (nama == "" || username == "") {
      showToast(
        "Nama dan Username wajib diisi",

        "warning",
      );

      return;
    }

    const payload = {
      Nama: nama,

      Username: username,

      Password: password,

      Role: role,
    };

    saveBtn.disabled = true;

    saveBtn.innerHTML = `

<i class="fa-solid fa-spinner fa-spin"></i>

Menyimpan...

`;

    try {
      let response;

      if (selectedID == null) {
        response = await fetch(
          "/api/users",

          {
            method: "POST",

            headers: {
              Authorization: "Bearer " + token,

              "Content-Type": "application/json",
            },

            body: JSON.stringify(payload),
          },
        );
      } else {
        response = await fetch(
          "/api/users/" + selectedID,

          {
            method: "PUT",

            headers: {
              Authorization: "Bearer " + token,

              "Content-Type": "application/json",
            },

            body: JSON.stringify(payload),
          },
        );
      }

      const data = await response.json();

      if (response.ok) {
        modal.hide();

        clearForm();

        showToast(data.message);

        loadUsers();
      } else {
        showToast(
          data.message,

          "error",
        );
      }
    } catch (err) {
      console.log(err);

      showToast(
        "Gagal menyimpan user",

        "error",
      );
    }

    saveBtn.disabled = false;

    saveBtn.innerHTML = `

<i class="fa-solid fa-floppy-disk"></i>

Simpan

`;
  },
);

// ===========================================
// DELETE USER
// ===========================================

const deleteModal = new bootstrap.Modal(document.getElementById("deleteModal"));

const deleteBtn = document.getElementById("deleteBtn");

let deleteID = null;

function deleteUser(id) {
  deleteID = id;

  deleteModal.show();
}

deleteBtn.addEventListener(
  "click",

  async () => {
    if (deleteID == null) return;

    deleteBtn.disabled = true;

    deleteBtn.innerHTML = `

<i class="fa-solid fa-spinner fa-spin"></i>

Menghapus...

`;

    try {
      const response = await fetch(
        "/api/users/" + deleteID,

        {
          method: "DELETE",

          headers: {
            Authorization: "Bearer " + token,
          },
        },
      );

      const data = await response.json();

      if (response.ok) {
        deleteModal.hide();

        showToast(data.message);

        loadUsers();
      } else {
        showToast(
          data.message,

          "error",
        );
      }
    } catch (err) {
      console.log(err);

      showToast(
        "Gagal menghapus user",

        "error",
      );
    }

    deleteBtn.disabled = false;

    deleteBtn.innerHTML = "Ya, Hapus";

    deleteID = null;
  },
);

// ===========================================
// LOGOUT
// ===========================================

document.getElementById("logoutBtn").addEventListener(
  "click",

  () => {
    localStorage.removeItem("token");

    localStorage.removeItem("user");

    localStorage.removeItem("role");

    window.location.href = "/";
  },
);

// ===========================================
// AUTO REFRESH
// ===========================================

setInterval(() => {
  loadUsers();
}, 30000);

// ===========================================
// RESET FORM SAAT MODAL DITUTUP
// ===========================================

document.getElementById("userModal").addEventListener(
  "hidden.bs.modal",

  () => {
    clearForm();
  },
);

// ===========================================
// LOADING TABLE
// ===========================================

function loadingTable() {
  table.innerHTML = `

<tr>

<td colspan="6">

<div class="text-center p-5">

<div
class="spinner-border
text-primary">

</div>

<p class="mt-3">

Memuat Data...

</p>

</div>

</td>

</tr>

`;
}

// ===========================================
// INIT
// ===========================================

loadingTable();

loadUsers();

console.log("Users Ready");