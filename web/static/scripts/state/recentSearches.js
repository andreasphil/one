function createRecentSearchesState(key = "searches", capacity = 10) {
  /** @type {string[]} */
  const searches = [];

  /** @param {string} search */
  function add(search) {
    const existing = searches.indexOf(search);
    if (existing > -1) searches.splice(existing, 1);

    searches.splice(0, 0, search);
    if (searches.length > capacity) searches.splice(capacity, searches.length - capacity);

    saveToStorage();
  }

  /** @param {string} search */
  function remove(search) {
    const existing = searches.indexOf(search);
    if (existing > -1) searches.splice(existing, 1);

    saveToStorage();
  }

  // Persisting ---------------------------------------------

  function loadFromStorage() {
    const raw = localStorage.getItem(key);
    if (!raw) return;

    try {
      searches.push(...JSON.parse(raw));
    } catch (e) {
      console.error("failed to restore searches from localStorage", e);
    }
  }

  function saveToStorage() {
    localStorage.setItem(key, JSON.stringify(searches));
  }

  loadFromStorage();

  return {
    addSearch: add,
    removeSearch: remove,
    searches: () => [...searches],
  };
}

/** @type {ReturnType<typeof createRecentSearchesState>} */
let state;

export function getRecentSearches() {
  return (state ??= createRecentSearchesState());
}
