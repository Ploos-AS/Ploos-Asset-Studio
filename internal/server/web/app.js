"use strict";
const grid = document.querySelector("#assets");
const status = document.querySelector("#status");
const next = document.querySelector("#next");
let cursor = "";
let filters = {};
const search = document.querySelector("#search");
async function load(after = "") {
  next.disabled = true;
  search.disabled = true;
  status.textContent = "Loading assets…";
  try {
    const query = new URLSearchParams({...filters, limit:"25", after});
    const response = await fetch("/api/v1/assets?" + query, {cache:"no-store"});
    if (!response.ok) throw new Error("Request failed");
    const page = await response.json();
    const cards = page.items.map(asset => {
      const card = document.createElement("article");
      const title = document.createElement("h3");
      title.textContent = asset.title;
      const info = document.createElement("p");
      info.textContent = asset.id + " · " + (asset.brand || "No brand");
      const versions = document.createElement("p");
      versions.textContent = (asset.versions || []).length + " version(s)";
      const latest = (asset.versions || []).at(-1);
      if (latest) {
        const preview = document.createElement("img");
        preview.alt = asset.title;
        preview.loading = "lazy";
        preview.src = "/api/v1/assets/" + encodeURIComponent(asset.id) + "/versions/" + encodeURIComponent(latest.id) + "/thumbnail";
        card.append(preview);
      }
      card.append(title, info, versions);
      return card;
    });
    grid.replaceChildren(...cards);
    cursor = page.next || "";
    next.hidden = !cursor;
    status.textContent = cards.length ? cards.length + " assets on this page" : "No assets on this page.";
  } catch {
    status.textContent = "Unable to load assets. Refresh to retry.";
  } finally {
    next.disabled = false;
    search.disabled = false;
  }
}
search.addEventListener("click", () => {
  filters = Object.fromEntries(["q","brand","collection","tag","source","tool"].map(key => [key, document.getElementById(key).value]));
  cursor = "";
  next.hidden = true;
  load();
});
next.addEventListener("click", () => load(cursor));
document.querySelector("#theme").addEventListener("click", () => {
  const root = document.documentElement;
  const dark = root.dataset.theme ? root.dataset.theme === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  root.dataset.theme = dark ? "light" : "dark";
});
function newID(prefix) {
  return prefix + "-" + crypto.randomUUID();
}
function localDateTime(date) {
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 16);
}
const view = new URLSearchParams(location.search).get("view");
if (view === "rights") {
  document.querySelector("h2").textContent = "Rights & Channel Management";
  document.querySelector(".eyebrow").textContent = "WORKSPACE / RIGHTS";
  document.querySelector("header div p:last-child").textContent = "Manage evidence, commercial decisions and channel rules.";
  document.querySelector("#filters").classList.add("inactive");
  document.querySelector("#rights-panel").hidden = false;
  status.textContent = "Review source documentation manually before approving commercial use.";
  const evidenceForm = document.querySelector("#evidence-form");
  const rightsForm = document.querySelector("#rights-form");
  const channelForm = document.querySelector("#channel-form");
  const approvalForm = document.querySelector("#approval-form");
  for (const [form, prefix] of [[evidenceForm,"evidence"],[rightsForm,"rights"],[approvalForm,"review"]]) {
    form.elements.id.value = newID(prefix);
  }
  evidenceForm.elements.captured_at.value = localDateTime(new Date());
  channelForm.elements.revision.value = "1";
  approvalForm.elements.listing_revision.value = "1";
  approvalForm.elements.channel_revision.value = "1";
  evidenceForm.elements.file.addEventListener("change", () => {
    const file = evidenceForm.elements.file.files[0];
    if (file && !evidenceForm.elements.title.value) evidenceForm.elements.title.value = file.name.slice(0, 512);
  });
  function bind(id, endpoint, prepare) {
    const form = document.getElementById(id);
    const feedback = form.querySelector("pre");
    const submit = form.querySelector('button[type="submit"]');
    form.addEventListener("submit", async event => {
      event.preventDefault();
      if (submit.disabled) return;
      submit.disabled = true;
      try {
        const body = await prepare(form, Object.fromEntries(new FormData(form)));
        const response = await fetch(endpoint, {method:"POST", headers:{"Content-Type":"application/json","X-Asset-Studio-Write":"1"}, body:JSON.stringify(body)});
        if (!response.ok) {
          const problem = await response.json().catch(() => ({}));
          throw new Error(problem.error || "Request failed (" + response.status + ").");
        }
        const saved = await response.json();
        feedback.textContent = "Saved: " + saved.id + (saved.decision ? " · " + saved.decision : "") + (saved.revision ? " · revision " + saved.revision : "");
        if (id === "evidence-form") {
          rightsForm.elements.evidence_ref.value = saved.id;
          form.elements.id.value = newID("evidence");
          form.elements.file.value = "";
          form.elements.title.value = "";
          form.elements.captured_at.value = localDateTime(new Date());
        } else if (id === "rights-form" || id === "approval-form") {
          form.elements.id.value = newID(id === "rights-form" ? "rights" : "review");
          form.elements.decision.value = "pending";
          if (id === "rights-form") form.elements.assessment.value = "unknown";
        } else if (id === "channel-form") {
          form.elements.revision.value = String(saved.revision + 1);
        }
      } catch (error) {
        feedback.textContent = error.message;
      } finally {
        submit.disabled = false;
      }
    });
  }
  bind("evidence-form", "/api/v1/evidence", async (form, data) => {
    const file = form.elements.file.files[0];
    if (!file || !file.size || file.size > 65536) throw new Error("Choose evidence up to 64 KiB.");
    delete data.file;
    data.captured_at = new Date(data.captured_at).toISOString();
    const bytes = new Uint8Array(await file.arrayBuffer());
    return {evidence:data, content:btoa(Array.from(bytes, b => String.fromCharCode(b)).join(""))};
  });
  bind("rights-form", "/api/v1/rights-reviews", async (form, data) => {
    const response = await fetch("/api/v1/assets/" + encodeURIComponent(data.asset_id), {cache:"no-store"});
    if (!response.ok) throw new Error("Asset lookup failed");
    const asset = await response.json();
    const version = asset.versions.find(v => v.id === data.version_id);
    if (!version) throw new Error("Version not found");
    return {...data, sha256:version.sha256, use:"commercial"};
  });
  bind("channel-form", "/api/v1/channels", async (form, data) => {
    for (const key of ["revision","max_title","max_description","max_tags","max_tag_length"]) data[key] = Number(data[key]);
    for (const key of ["require_description","require_tags"]) data[key] = form.elements[key].checked;
    for (const key of ["verified_at","review_by"]) data[key] = new Date(data[key]).toISOString();
    data.locales = data.locales.split(",").map(s => s.trim()).filter(Boolean);
    data.destination = data.id;
    return data;
  });
  bind("approval-form", "/api/v1/listing-reviews", async (form, data) => ({...data, listing_revision:Number(data.listing_revision), channel_revision:Number(data.channel_revision)}));
  document.querySelector("#validate-listing").addEventListener("click", async () => {
    const form = document.querySelector("#approval-form");
    const feedback = form.querySelector("pre");
    const query = new URLSearchParams();
    for (const key of ["listing_id","listing_revision","channel_id","channel_revision"]) query.set(key, form.elements[key].value);
    try {
      const response = await fetch("/api/v1/listing-validation?" + query, {cache:"no-store"});
      if (!response.ok) throw new Error("Validation lookup failed");
      feedback.textContent = JSON.stringify(await response.json(), null, 2);
    } catch (error) {
      feedback.textContent = error.message;
    }
  });
} else if (view === "exports") {
  document.querySelector("h2").textContent = "Export Studio";
  document.querySelector("#filters").hidden = true;
  document.querySelector("#filters").classList.add("inactive");
  document.querySelector("#export-panel").hidden = false;
  const form = document.querySelector("#export-form");
  const feedback = document.querySelector("#export-status");
  const submit = form.querySelector('button[type="submit"]');
  submit.disabled = true;
  let busy = false;
  let after = "";
  const button = next.cloneNode(true);
  next.replaceWith(button);
  async function loadExports() {
    button.disabled = true;
    try {
      const response = await fetch("/api/v1/listings?" + new URLSearchParams({after}), {cache:"no-store"});
      if (!response.ok) throw new Error("Listing lookup failed");
      const page = await response.json();
      grid.replaceChildren(...page.items.map(item => {
        const card = document.createElement("article");
        const title = document.createElement("h3");
        title.textContent = item.title;
        const info = document.createElement("p");
        info.textContent = item.destination + " · " + item.locale + " · Revision " + item.revision;
        const select = document.createElement("button");
        select.type = "button";
        select.textContent = "Select for export";
        select.addEventListener("click", () => {
          if (busy) return;
          form.elements.listing_id.value = item.id;
          form.elements.channel_id.value = item.destination;
          submit.disabled = false;
          feedback.textContent = "Selected " + item.title + ". Latest revision and rights will be checked by the server.";
        });
        card.append(title, info, select);
        return card;
      }));
      after = page.next || "";
      button.hidden = !after;
      status.textContent = "Select a listing for export.";
    } catch {
      status.textContent = "Unable to load listings.";
    } finally {
      button.disabled = false;
    }
  }
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (busy || !form.elements.listing_id.value) return;
    busy = true;
    submit.disabled = true;
    feedback.textContent = "Checking authorization and preparing ZIP…";
    try {
      const body = Object.fromEntries(["listing_id","channel_id","territory"].map(key => [key, form.elements[key].value.trim()]));
      const response = await fetch("/api/v1/exports", {method:"POST", cache:"no-store", headers:{"Content-Type":"application/json","X-Asset-Studio-Write":"1"}, body:JSON.stringify(body)});
      if (!response.ok) {
        const messages = {400:"Invalid export scope.",401:"Authentication required.",403:"Request rejected by local security.",405:"Enable password-protected operation.",409:"Export unavailable or not authorized. Check current approvals and evidence.",503:"Another export is running. Try again."};
        throw new Error(messages[response.status] || "Export failed.");
      }
      if (response.headers.get("Content-Type") !== "application/zip") throw new Error("Unexpected export response.");
      const url = URL.createObjectURL(await response.blob());
      const link = document.createElement("a");
      link.href = url;
      link.download = "product-export.zip";
      document.body.append(link);
      link.click();
      link.remove();
      setTimeout(() => URL.revokeObjectURL(url), 30000);
      feedback.textContent = "Authorized ZIP prepared; download requested.";
    } catch (error) {
      feedback.textContent = error.message;
    } finally {
      busy = false;
      submit.disabled = false;
    }
  });
  button.addEventListener("click", loadExports);
  loadExports();
} else if (view === "listings") {
  document.querySelector("h2").textContent = "Listing Studio";
  document.querySelector("#filters").hidden = true;
  document.querySelector("#filters").classList.add("inactive");
  const editor = document.querySelector("#editor");
  editor.hidden = false;
  const form = document.querySelector("#listing-form");
  const feedback = document.querySelector("#editor-status");
  const fields = ["id","asset_id","version_id","brand_id","destination","locale"];
  let revision = 1;
  let saving = false;
  function counts() {
    document.querySelector("#counts").textContent = Array.from(form.elements.title.value).length + " title characters · " + Array.from(form.elements.description.value).length + " description characters · " + tags().length + " tags";
  }
  function tags() {
    return form.elements.tags.value.split("\n").map(s => s.trim()).filter(Boolean);
  }
  function edit(item) {
    if (saving) return;
    form.reset();
    revision = item ? item.revision + 1 : 1;
    for (const key of fields) {
      form.elements[key].value = item ? item[key] : (key === "id" ? newID("listing") : "");
      form.elements[key].readOnly = Boolean(item);
    }
    for (const key of ["title","description"]) form.elements[key].value = item ? item[key] || "" : "";
    form.elements.tags.value = item ? (item.tags || []).join("\n") : "";
    feedback.textContent = "Editing draft revision " + revision + ". Channel rules not yet checked.";
    counts();
  }
  form.addEventListener("input", counts);
  document.querySelector("#new-listing").addEventListener("click", () => edit(null));
  form.addEventListener("submit", async event => {
    event.preventDefault();
    if (saving) return;
    saving = true;
    const submit = form.querySelector('button[type="submit"]');
    submit.disabled = true;
    feedback.textContent = "Saving…";
    try {
      const draft = Object.fromEntries([...fields,"title","description"].map(key => [key, form.elements[key].value.trim()]));
      draft.revision = revision;
      draft.tags = tags();
      const assetResponse = await fetch("/api/v1/assets/" + encodeURIComponent(draft.asset_id), {cache:"no-store"});
      if (!assetResponse.ok) throw new Error("Asset lookup failed");
      const asset = await assetResponse.json();
      const version = asset.versions.find(v => v.id === draft.version_id);
      if (!version) throw new Error("Asset version not found");
      draft.sha256 = version.sha256;
      const response = await fetch("/api/v1/listings", {method:"POST", headers:{"Content-Type":"application/json","X-Asset-Studio-Write":"1"}, body:JSON.stringify(draft)});
      if (!response.ok) throw new Error("Save failed (" + response.status + "). Check authentication, scope and revision.");
      const saved = await response.json();
      saving = false;
      edit(saved);
      feedback.textContent = "Saved draft revision " + saved.revision + ".";
      listingCursor = "";
      await loadListings();
    } catch (error) {
      feedback.textContent = error.message;
    } finally {
      saving = false;
      submit.disabled = false;
    }
  });
  edit(null);
  let listingCursor = "";
  const button = next.cloneNode(true);
  next.replaceWith(button);
  async function loadListings() {
    button.disabled = true;
    status.textContent = "Loading listings…";
    try {
      const response = await fetch("/api/v1/listings?" + new URLSearchParams({after:listingCursor}), {cache:"no-store"});
      if (!response.ok) throw new Error("Request failed");
      const page = await response.json();
      grid.replaceChildren(...page.items.map(item => {
        const card = document.createElement("article");
        for (const value of [item.title, item.destination + " · " + item.locale, "Revision " + item.revision, item.description, (item.tags || []).join(", ")]) {
          const line = document.createElement("p");
          line.textContent = value;
          card.append(line);
        }
        const editButton = document.createElement("button");
        editButton.type = "button";
        editButton.textContent = "Edit next revision";
        editButton.addEventListener("click", () => edit(item));
        card.append(editButton);
        return card;
      }));
      listingCursor = page.next || "";
      button.hidden = !listingCursor;
      status.textContent = page.items.length ? "Latest listing revisions" : "No listings on this page.";
    } catch {
      status.textContent = "Unable to load listings.";
    } finally {
      button.disabled = false;
    }
  }
  button.addEventListener("click", loadListings);
  loadListings();
} else {
  load();
}
