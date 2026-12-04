const state = {
  token: localStorage.getItem("token"),
  page: 1,
  limit: 5,
  totalPage: 1,
  search: "",
  status: "",
};

const $ = (selector) => document.querySelector(selector);

async function api(path, options = {}) {
  const headers = { "Content-Type": "application/json" };
  if (state.token) {
    headers.Authorization = "Bearer " + state.token;
  }

  const res = await fetch(path, { ...options, headers });
  const body = await res.json().catch(() => ({}));

  if (res.status === 401 && state.token) {
    logout();
  }
  if (!res.ok) {
    throw new Error(body.meta?.message || "Terjadi kesalahan");
  }
  return body;
}

function showMessage(el, text, type) {
  el.textContent = text;
  el.className = "message " + (type || "");
}

function formatDate(value) {
  return new Date(value).toLocaleString("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function switchTab(name) {
  document.querySelectorAll(".tab").forEach((tab) => {
    tab.classList.toggle("active", tab.dataset.tab === name);
  });
  $("#login-form").hidden = name !== "login";
  $("#register-form").hidden = name !== "register";
  showMessage($("#auth-message"), "");
}

function showAuth() {
  $("#auth-view").hidden = false;
  $("#todo-view").hidden = true;
}

async function showTodos() {
  $("#auth-view").hidden = true;
  $("#todo-view").hidden = false;

  try {
    const me = await api("/me");
    $("#user-info").textContent = me.data.name + " (" + me.data.email + ")";
    await loadTodos();
  } catch (err) {
    showMessage($("#todo-message"), err.message, "error");
  }
}

function logout() {
  state.token = null;
  localStorage.removeItem("token");
  resetTodoForm();
  showAuth();
}

async function loadTodos() {
  const params = new URLSearchParams({ page: state.page, limit: state.limit });
  if (state.search) params.set("search", state.search);
  if (state.status) params.set("status", state.status);

  try {
    const res = await api("/todos?" + params.toString());
    state.totalPage = Math.max(res.meta.info.total_page, 1);

    if (state.page > state.totalPage) {
      state.page = state.totalPage;
      return loadTodos();
    }

    renderTodos(res.data);
    $("#page-info").textContent = "Halaman " + state.page + " dari " + state.totalPage + " · " + res.meta.info.total + " todo";
    $("#prev-btn").disabled = state.page <= 1;
    $("#next-btn").disabled = state.page >= state.totalPage;
  } catch (err) {
    showMessage($("#todo-message"), err.message, "error");
  }
}

function renderTodos(todos) {
  const list = $("#todo-list");
  list.innerHTML = "";

  const existingEmpty = $("#empty-state");
  if (existingEmpty) existingEmpty.remove();

  if (todos.length === 0) {
    const empty = document.createElement("p");
    empty.id = "empty-state";
    empty.className = "empty";
    empty.textContent = state.search || state.status ? "Tidak ada todo yang cocok." : "Belum ada todo.";
    list.after(empty);
    return;
  }

  todos.forEach((todo) => {
    const li = document.createElement("li");
    li.className = "todo-item" + (todo.is_completed ? " done" : "");

    const checkbox = document.createElement("input");
    checkbox.type = "checkbox";
    checkbox.checked = todo.is_completed;
    checkbox.addEventListener("change", () => toggleTodo(todo, checkbox.checked));

    const bodyEl = document.createElement("div");
    bodyEl.className = "todo-body";

    const title = document.createElement("p");
    title.className = "todo-title";
    title.textContent = todo.title;
    bodyEl.appendChild(title);

    if (todo.description) {
      const desc = document.createElement("p");
      desc.className = "todo-desc";
      desc.textContent = todo.description;
      bodyEl.appendChild(desc);
    }

    const date = document.createElement("p");
    date.className = "todo-date";
    date.textContent = formatDate(todo.created_at);
    bodyEl.appendChild(date);

    const actions = document.createElement("div");
    actions.className = "todo-actions";

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "secondary";
    editBtn.textContent = "Edit";
    editBtn.addEventListener("click", () => editTodo(todo));

    const deleteBtn = document.createElement("button");
    deleteBtn.type = "button";
    deleteBtn.className = "danger";
    deleteBtn.textContent = "Hapus";
    deleteBtn.addEventListener("click", () => deleteTodo(todo));

    actions.append(editBtn, deleteBtn);
    li.append(checkbox, bodyEl, actions);
    list.appendChild(li);
  });
}

async function toggleTodo(todo, checked) {
  try {
    await api("/todos/" + todo.id, {
      method: "PUT",
      body: JSON.stringify({ title: todo.title, description: todo.description, is_completed: checked }),
    });
    await loadTodos();
  } catch (err) {
    showMessage($("#todo-message"), err.message, "error");
  }
}

function editTodo(todo) {
  const form = $("#todo-form");
  form.id.value = todo.id;
  form.title.value = todo.title;
  form.description.value = todo.description;
  $("#todo-submit").textContent = "Simpan";
  $("#todo-cancel").hidden = false;
  form.title.focus();
}

function resetTodoForm() {
  const form = $("#todo-form");
  form.reset();
  form.id.value = "";
  $("#todo-submit").textContent = "Tambah";
  $("#todo-cancel").hidden = true;
}

async function deleteTodo(todo) {
  if (!confirm('Hapus todo "' + todo.title + '"?')) return;

  try {
    await api("/todos/" + todo.id, { method: "DELETE" });
    showMessage($("#todo-message"), "Todo berhasil dihapus", "success");
    await loadTodos();
  } catch (err) {
    showMessage($("#todo-message"), err.message, "error");
  }
}

document.querySelectorAll(".tab").forEach((tab) => {
  tab.addEventListener("click", () => switchTab(tab.dataset.tab));
});

$("#login-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;

  try {
    const res = await api("/login", {
      method: "POST",
      body: JSON.stringify({ email: form.email.value, password: form.password.value }),
    });
    state.token = res.data.token;
    localStorage.setItem("token", state.token);
    form.reset();
    state.page = 1;
    showTodos();
  } catch (err) {
    showMessage($("#auth-message"), err.message, "error");
  }
});

$("#register-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;

  try {
    await api("/register", {
      method: "POST",
      body: JSON.stringify({ name: form.name.value, email: form.email.value, password: form.password.value }),
    });
    const email = form.email.value;
    form.reset();
    switchTab("login");
    $("#login-form").email.value = email;
    showMessage($("#auth-message"), "Register berhasil, silakan login", "success");
  } catch (err) {
    showMessage($("#auth-message"), err.message, "error");
  }
});

$("#todo-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  const id = form.id.value;
  const payload = { title: form.title.value, description: form.description.value };

  try {
    if (id) {
      await api("/todos/" + id, { method: "PUT", body: JSON.stringify(payload) });
      showMessage($("#todo-message"), "Todo berhasil diupdate", "success");
    } else {
      await api("/todos", { method: "POST", body: JSON.stringify(payload) });
      showMessage($("#todo-message"), "Todo berhasil ditambahkan", "success");
      state.page = 1;
    }
    resetTodoForm();
    await loadTodos();
  } catch (err) {
    showMessage($("#todo-message"), err.message, "error");
  }
});

$("#todo-cancel").addEventListener("click", resetTodoForm);
$("#logout-btn").addEventListener("click", logout);

let searchTimer;
$("#search").addEventListener("input", (e) => {
  clearTimeout(searchTimer);
  searchTimer = setTimeout(() => {
    state.search = e.target.value.trim();
    state.page = 1;
    loadTodos();
  }, 300);
});

$("#status").addEventListener("change", (e) => {
  state.status = e.target.value;
  state.page = 1;
  loadTodos();
});

$("#prev-btn").addEventListener("click", () => {
  if (state.page > 1) {
    state.page--;
    loadTodos();
  }
});

$("#next-btn").addEventListener("click", () => {
  if (state.page < state.totalPage) {
    state.page++;
    loadTodos();
  }
});

if (state.token) {
  showTodos();
} else {
  showAuth();
}
