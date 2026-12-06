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
if (new URLSearchParams(location.search).get("view") === "listings") {
  document.querySelector("h2").textContent = "Listing Studio";
  document.querySelector("#filters").hidden = true;
  document.querySelector("#filters").classList.add("inactive");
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
        return card;
      }));
      listingCursor = page.next || "";
      button.hidden = !listingCursor;
      status.textContent = page.items.length ? "Read-only listing revisions" : "No listings on this page.";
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
