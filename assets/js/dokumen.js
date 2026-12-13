// ======================================================
// E-ARSIP RSA + AES
// DOKUMEN.JS
// ======================================================

// ======================================================
// AUTH
// ======================================================

const token = localStorage.getItem("token");

if (!token) {
  window.location.href = "/";
}

// ======================================================
// USER
// ======================================================

const user = JSON.parse(
  localStorage.getItem("user") || "null"
);

const rawRole =
  user?.role ||
  user?.Role ||
  localStorage.getItem("role") ||
  "";

const role = String(rawRole).trim().toLowerCase();

const isAdmin =
  role === "admin" ||
  role === "administrator";

const userMenuLink = document.querySelector('a[href="/users"]');
if (userMenuLink && userMenuLink.parentElement) {
  if (isAdmin) {
    userMenuLink.parentElement.style.display = "";
  } else {
    userMenuLink.parentElement.remove();
  }
}

// ======================================================
// GLOBAL
// ======================================================

let documents = [];
let selectedCategory = "Semua";

const DOCUMENT_CATEGORIES = [
  "Semua",
  "Surat Masuk",
  "Surat Keluar",
  "SK & Keputusan",
  "Keuangan",
  "Akademik / Kesiswaan",
  "Kepegawaian",
  "Lainnya",
];

// ======================================================
// HELPER
// ======================================================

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

  const dt = new Date(value);

  if (isNaN(dt.getTime()) || dt.getFullYear() <= 1) return "-";

  return dt.toLocaleDateString("id-ID");
}

// ======================================================
// ELEMENT
// ======================================================

const table =
  document.getElementById("documentTable");

const totalDokumen =
  document.getElementById("totalDokumen");

const totalEncrypt =
  document.getElementById("totalEncrypt");

const totalDecrypt =
  document.getElementById("totalDecrypt");

const username =
  document.getElementById("username");

const toast =
  document.getElementById("toast");

const toastText =
  document.getElementById("toastText");

const uploadForm =
  document.getElementById("uploadForm");

const kategoriInput =
  document.getElementById("kategori");

const categoryTabs =
  document.getElementById("categoryTabs");

const fileInput =
  document.getElementById("file");

const search =
  document.getElementById("search");

const uploadBox =
  document.querySelector(".upload-box");

// ======================================================
// USER NAME
// ======================================================

if (user && username) {

  username.innerHTML =
    user.nama ||
    user.Nama ||
    user.username ||
    user.Username ||
    "User";
}

// ======================================================
// TOAST
// ======================================================

function showToast(
  message,
  type = "success"
) {

  if (!toast || !toastText) {
    alert(message);
    return;
  }

  toast.className =
    "toast-custom";

  if (type === "error") {
    toast.classList.add("error");
  }

  if (type === "warning") {
    toast.classList.add("warning");
  }

  toastText.innerHTML =
    message;

  toast.classList.add("show");

  setTimeout(() => {

    toast.classList.remove("show");

  }, 3000);
}

// ======================================================
// LOAD DOCUMENT
// ======================================================

async function loadDocuments() {

  try {

    const response =
      await fetch(
        "/api/documents",
        {
          headers: {
            Authorization:
              "Bearer " + token,
          },
        }
      );

    if (response.status === 401) {

      localStorage.removeItem("token");
      localStorage.removeItem("user");

      window.location.href = "/";

      return;
    }

    const data =
      await response.json();

    if (!response.ok) {

      showToast(
        data.message ||
        "Gagal mengambil data dokumen",
        "error"
      );

      return;
    }

    documents =
      Array.isArray(data)
        ? data
        : [];

    renderCategoryTabs();
    renderDocuments();
    loadStatistic();

  } catch (err) {

    console.error(err);

    showToast(
      "Gagal mengambil data dokumen",
      "error"
    );
  }
}

// ======================================================
// STATISTIC
// ======================================================

function loadStatistic() {

  let encrypt = 0;
  let decrypt = 0;

  documents.forEach(
    (doc) => {

      const status =
        String(
          doc.status || ""
        ).toLowerCase();

      if (
        status ===
        "terenkripsi"
      ) {
        encrypt++;
      }

      if (
        status ===
        "terdekripsi"
      ) {
        decrypt++;
      }
    }
  );

  if (totalDokumen) {
    totalDokumen.innerHTML =
      documents.length;
  }

  if (totalEncrypt) {
    totalEncrypt.innerHTML =
      encrypt;
  }

  if (totalDecrypt) {
    totalDecrypt.innerHTML =
      decrypt;
  }
}

// ======================================================
// BADGE
// ======================================================

function badge(status) {

  switch (
    String(status || "").toLowerCase()
  ) {

    case "terenkripsi":

      return `
        <span class="badge-status badge-encrypt">
          <i class="fa-solid fa-lock"></i>
          Terenkripsi
        </span>
      `;

    case "terdekripsi":

      return `
        <span class="badge-status badge-decrypt">
          <i class="fa-solid fa-lock-open"></i>
          Terdekripsi
        </span>
      `;

    default:

      return `
        <span class="badge-status badge-original">
          <i class="fa-solid fa-file"></i>
          Original
        </span>
      `;
  }
}

// ======================================================
// KATEGORI TABS
// ======================================================

function getDocCategory(doc) {
  const k = String(doc?.kategori || doc?.Kategori || "").trim();
  return k || "Lainnya";
}

function renderCategoryTabs() {
  if (!categoryTabs) return;

  const counts = {};
  documents.forEach((doc) => {
    const cat = getDocCategory(doc);
    counts[cat] = (counts[cat] || 0) + 1;
  });

  // Sertakan kategori tambahan jika ada data kategori di luar daftar bawaan
  const allCats = [...DOCUMENT_CATEGORIES];
  Object.keys(counts).forEach((cat) => {
    if (!allCats.includes(cat)) allCats.push(cat);
  });

  categoryTabs.innerHTML = allCats
    .map((cat) => {
      const count = cat === "Semua" ? documents.length : (counts[cat] || 0);
      const active = selectedCategory === cat ? "active" : "";
      return `
        <button
          type="button"
          class="category-tab ${active}"
          data-category="${escapeHTML(cat)}"
        >
          <span>${escapeHTML(cat)}</span>
          <span class="count">${count}</span>
        </button>
      `;
    })
    .join("");
}

if (categoryTabs) {
  categoryTabs.addEventListener("click", (e) => {
    const btn = e.target.closest(".category-tab");
    if (!btn) return;
    selectedCategory = btn.dataset.category || "Semua";
    renderCategoryTabs();
    renderDocuments();
  });
}

// ======================================================
// RENDER DOCUMENT
// ======================================================

function renderDocuments() {

  if (!table) return;

  table.innerHTML = "";

  const keyword = String(search?.value || "").trim().toLowerCase();

  const filteredDocs = documents.filter((doc) => {
    const cat = getDocCategory(doc);
    const matchesCategory =
      selectedCategory === "Semua" || cat === selectedCategory;

    const nama = String(doc.nama_dokumen || doc.NamaDokumen || "").toLowerCase();
    const status = String(doc.status || "").toLowerCase();
    const matchesSearch =
      !keyword ||
      nama.includes(keyword) ||
      cat.toLowerCase().includes(keyword) ||
      status.includes(keyword);

    return matchesCategory && matchesSearch;
  });

  if (filteredDocs.length === 0) {

    const emptyMsg =
      documents.length === 0
        ? "Upload dokumen pertama Anda"
        : "Tidak ada dokumen pada kategori atau pencarian ini";

    table.innerHTML = `
      <tr>
        <td colspan="6">

          <div class="empty-data">

            <i class="fa-solid fa-folder-open"></i>

            <h4>
              Belum Ada Dokumen
            </h4>

            <p>
              ${emptyMsg}
            </p>

          </div>

        </td>
      </tr>
    `;

    return;
  }

  filteredDocs.forEach(
    (doc, index) => {

      // Field baru dari tabel dokumen tunggal
      const id =
        doc.id_dokumen ||
        doc.IDDokumen;

      const nama =
        doc.nama_dokumen ||
        doc.NamaDokumen ||
        "Tanpa Nama";

      const kategori = getDocCategory(doc);

      const status =
        doc.status ||
        "terenkripsi";

      const createdAt =
        doc.created_at ||
        doc.CreatedAt;

      const isEncrypted =
        String(status).toLowerCase() === "terenkripsi";

      const isDecrypted =
        String(status).toLowerCase() === "terdekripsi";

      // ==================================================
      // AKSI BERDASARKAN ROLE
      // - User: tidak bisa decrypt, hanya download jika sudah terdekripsi
      // - Admin: bisa decrypt, download file .enc langsung tanpa decrypt, & delete
      // ==================================================

      let actionsHtml = "";

      if (isAdmin) {
        const downloadDecryptedBtn = isDecrypted
          ? `
            <button
              class="btn-action btn-download"
              onclick="downloadFile(${id}, 'decrypted')"
              title="Download dokumen terdekripsi"
            >
              <i class="fa-solid fa-download"></i>
              Download
            </button>
          `
          : "";

        const downloadEncryptedBtn = `
          <button
            class="btn-action btn-download-enc"
            onclick="downloadFile(${id}, 'encrypted')"
            title="Download file terenkripsi (.enc) tanpa dekripsi"
          >
            <i class="fa-solid fa-file-shield"></i>
            ${isDecrypted ? ".enc" : "Download .enc"}
          </button>
        `;

        actionsHtml = `
          <button
            class="btn-action btn-encrypt"
            onclick="encryptFile(${id})"
            ${!isDecrypted ? "disabled" : ""}
            title="Enkripsi ulang dokumen setelah didekripsi"
          >
            <i class="fa-solid fa-lock"></i>
            Encrypt
          </button>

          <button
            class="btn-action btn-decrypt"
            onclick="decryptFile(${id})"
            ${!isEncrypted ? "disabled" : ""}
          >
            <i class="fa-solid fa-lock-open"></i>
            Decrypt
          </button>

          ${downloadDecryptedBtn}
          ${downloadEncryptedBtn}

          <button
            class="btn-action btn-delete"
            onclick="deleteFile(${id})"
          >
            <i class="fa-solid fa-trash"></i>
            Delete
          </button>
        `;
      } else {
        actionsHtml = `
          <button
            class="btn-action btn-download"
            onclick="downloadFile(${id}, 'decrypted')"
            ${!isDecrypted ? 'disabled title="Menunggu dekripsi oleh Administrator"' : ""}
          >
            <i class="fa-solid fa-download"></i>
            Download
          </button>
        `;
      }

      // ==================================================
      // RENDER
      // ==================================================

      table.innerHTML += `

        <tr class="fade-up">

          <td>
            ${index + 1}
          </td>

          <td>

            <div class="file-name">

              <i class="fa-solid fa-file-lines"></i>

              ${escapeHTML(nama)}

            </div>

          </td>

          <td>

            <span class="badge-category">
              <i class="fa-solid fa-tag"></i>
              ${escapeHTML(kategori)}
            </span>

          </td>

          <td>

            ${badge(status)}

          </td>

          <td>

            ${formatDate(createdAt)}

          </td>

          <td>

            <div class="action-group">

              ${actionsHtml}

            </div>

          </td>

        </tr>

      `;
    }
  );
}

// ======================================================
// UPLOAD
// (Enkripsi otomatis dilakukan di server setelah upload)
// ======================================================

if (uploadForm) {

  uploadForm.addEventListener(
    "submit",
    async function (e) {

      e.preventDefault();

      const file =
        fileInput?.files?.[0];

      if (!file) {

        showToast(
          "Pilih dokumen terlebih dahulu",
          "warning"
        );

        return;
      }

      const formData =
        new FormData();

      formData.append(
        "file",
        file
      );

      formData.append(
        "kategori",
        kategoriInput?.value || "Lainnya"
      );

      const btn =
        document.querySelector(
          ".btn-upload"
        );

      if (btn) {

        btn.disabled = true;

        btn.classList.add(
          "btn-loading"
        );

        btn.innerHTML = `
          <i class="fa-solid fa-spinner fa-spin"></i>
          Mengupload & Mengenkripsi...
        `;
      }

      try {

        const response =
          await fetch(
            "/api/documents/upload",
            {
              method: "POST",

              headers: {
                Authorization:
                  "Bearer " + token,
              },

              body: formData,
            }
          );

        const data =
          await response.json();

        if (response.ok) {

          showToast(
            data.message ||
            "Upload & enkripsi berhasil"
          );

          fileInput.value = "";

          loadDocuments();

        } else {

          showToast(
            data.message ||
            "Upload gagal",
            "error"
          );
        }

      } catch (err) {

        console.error(err);

        showToast(
          "Upload gagal",
          "error"
        );

      } finally {

        if (btn) {

          btn.disabled = false;

          btn.classList.remove(
            "btn-loading"
          );

          btn.innerHTML = `
            <i class="fa-solid fa-upload"></i>
            Upload Dokumen
          `;
        }
      }
    }
  );
}

// ======================================================
// RE-ENCRYPT (SETELAH DIDEKRIPSI)
// ======================================================

async function encryptFile(id) {

  if (!isAdmin) {
    showToast(
      "Hanya Administrator yang dapat mengenkripsi ulang dokumen",
      "error"
    );
    return;
  }

  if (
    !confirm(
      "Enkripsi kembali dokumen ini? File hasil dekripsi di server akan dihapus."
    )
  ) {
    return;
  }

  try {

    const response =
      await fetch(
        "/api/documents/encrypt/" +
          id,
        {
          method: "POST",

          headers: {
            Authorization:
              "Bearer " + token,
          },
        }
      );

    const data =
      await response.json();

    if (response.ok) {

      showToast(
        data.message ||
        "Dokumen berhasil dienkripsi kembali"
      );

      loadDocuments();

    } else {

      showToast(
        data.message ||
        "Encrypt gagal",
        "error"
      );
    }

  } catch (err) {

    console.error(err);

    showToast(
      "Encrypt gagal",
      "error"
    );
  }
}

// ======================================================
// DECRYPT
// ======================================================

async function decryptFile(id) {

  if (!isAdmin) {
    showToast(
      "Hanya Administrator yang dapat mendekripsi dokumen",
      "error"
    );
    return;
  }

  if (
    !confirm(
      "Decrypt dokumen ini?"
    )
  ) {
    return;
  }

  try {

    const response =
      await fetch(
        "/api/documents/decrypt/" +
          id,
        {
          method: "POST",

          headers: {
            Authorization:
              "Bearer " + token,
          },
        }
      );

    const data =
      await response.json();

    if (response.ok) {

      showToast(
        data.message
      );

      loadDocuments();

    } else {

      showToast(
        data.message ||
        "Decrypt gagal",
        "error"
      );
    }

  } catch (err) {

    console.error(err);

    showToast(
      "Decrypt gagal",
      "error"
    );
  }
}

// ======================================================
// DOWNLOAD
// ======================================================

async function downloadFile(id, type = "") {

  try {
    const query = type === "encrypted" ? "?type=encrypted" : "";

    const response =
      await fetch(
        "/api/documents/download/" +
          id +
          query,
        {
          headers: {
            Authorization:
              "Bearer " + token,
          },
        }
      );

    if (!response.ok) {

      let message =
        "Download gagal";

      try {

        const data =
          await response.json();

        message =
          data.message ||
          message;

      } catch (_) {}

      showToast(
        message,
        "error"
      );

      return;
    }

    let filename = "";
    const disposition = response.headers.get("Content-Disposition") || "";
    const match = disposition.match(/filename\*?=(?:UTF-8'')?["']?([^"';]+)["']?/i);
    if (match && match[1]) {
      filename = decodeURIComponent(match[1]);
    }

    const blob =
      await response.blob();

    const url =
      window.URL.createObjectURL(
        blob
      );

    const a =
      document.createElement(
        "a"
      );

    a.href = url;

    a.download = filename || "";

    document.body.appendChild(
      a
    );

    a.click();

    a.remove();

    window.URL.revokeObjectURL(
      url
    );

    showToast(
      "Download berhasil"
    );

  } catch (err) {

    console.error(err);

    showToast(
      "Download gagal",
      "error"
    );
  }
}

// ======================================================
// DELETE
// ADMIN ONLY
// ======================================================

async function deleteFile(id) {

  // Perlindungan frontend
  if (!isAdmin) {

    showToast(
      "Anda tidak memiliki akses untuk menghapus dokumen",
      "error"
    );

    return;
  }

  if (
    !confirm(
      "Hapus dokumen ini?"
    )
  ) {
    return;
  }

  try {

    const response =
      await fetch(
        "/api/documents/" +
          id,
        {
          method: "DELETE",

          headers: {
            Authorization:
              "Bearer " + token,
          },
        }
      );

    const data =
      await response.json();

    if (response.ok) {

      showToast(
        data.message
      );

      loadDocuments();

    } else {

      showToast(
        data.message ||
        "Gagal menghapus dokumen",
        "error"
      );
    }

  } catch (err) {

    console.error(err);

    showToast(
      "Gagal menghapus dokumen",
      "error"
    );
  }
}

// ======================================================
// SEARCH
// ======================================================

if (search) {

  search.addEventListener(
    "input",
    function () {
      renderDocuments();
    }
  );
}

// ======================================================
// DRAG & DROP
// ======================================================

if (uploadBox) {

  uploadBox.addEventListener(
    "dragover",
    function (e) {

      e.preventDefault();

      uploadBox.classList.add(
        "dragover"
      );
    }
  );

  uploadBox.addEventListener(
    "dragleave",
    function () {

      uploadBox.classList.remove(
        "dragover"
      );
    }
  );

  uploadBox.addEventListener(
    "drop",
    function (e) {

      e.preventDefault();

      uploadBox.classList.remove(
        "dragover"
      );

      if (fileInput) {

        fileInput.files =
          e.dataTransfer.files;
      }
    }
  );
}

// ======================================================
// FILE SELECT
// ======================================================

if (fileInput) {

  fileInput.addEventListener(
    "change",
    () => {

      if (
        fileInput.files.length > 0
      ) {

        showToast(
          fileInput.files[0].name +
          " dipilih"
        );
      }
    }
  );
}

// ======================================================
// LOGOUT
// ======================================================

const logoutBtn =
  document.getElementById(
    "logoutBtn"
  );

if (logoutBtn) {

  logoutBtn.addEventListener(
    "click",
    () => {

      if (
        !confirm(
          "Logout sekarang?"
        )
      ) {
        return;
      }

      localStorage.removeItem(
        "token"
      );

      localStorage.removeItem(
        "user"
      );

      localStorage.removeItem(
        "role"
      );

      window.location.href =
        "/";
    }
  );
}

// ======================================================
// AUTO REFRESH
// ======================================================

setInterval(
  () => {
    loadDocuments();
  },
  30000
);

// ======================================================
// ESCAPE SEARCH
// ======================================================

document.addEventListener(
  "keydown",
  function (e) {

    if (
      e.key === "Escape" &&
      search
    ) {

      search.value = "";

      renderDocuments();
    }
  }
);

// ======================================================
// START
// ======================================================

loadDocuments();

console.log(
  "E-Arsip RSA + AES Document Ready — Auto Encrypt on Upload"
);
