/**
 * app.js — Browser-side logic for the Money Converter web application.
 *
 * This script runs inside the user's web browser and handles four tasks:
 *   1. Loading the list of supported currencies from the Go server (/codes).
 *   2. Sending conversion requests to the Go server (/convert) as the user types.
 *   3. Saving and displaying the 5 most recent conversions in browser localStorage.
 *   4. Saving and loading up to 3 favorite currency pairs in browser localStorage.
 */

// In-memory list of currencies fetched from GET /codes on page startup.
let currencies = [];

/**
 * Fetches the list of supported currencies from our Go backend and fills
 * every currency dropdown menu on the page (main converter + 3 favorite rows).
 */
async function loadCurrencies() {
    try {
        const response = await fetch('/codes');
        if (!response.ok) {
            document.getElementById('result').textContent = 'Unable to load currency list';
            return;
        }

        currencies = await response.json();

        populateSelect(document.getElementById('from'));
        populateSelect(document.getElementById('to'));

        document.querySelectorAll('.fav-from, .fav-to').forEach(populateSelect);

        // Restore any previously saved favorite currency selections from localStorage.
        loadFavoritesIntoDropdowns();
    } catch (error) {
        document.getElementById('result').textContent = 'Network error while loading currencies';
    }
}

/**
 * Appends one <option> element per supported currency to a given <select> dropdown.
 * Each currency object from /codes has the shape: { Code: "USD", Name: "United States Dollar" }.
 */
function populateSelect(select) {
    for (const currency of currencies) {
        const option = document.createElement('option');
        option.value = currency.Code;
        option.textContent = `${currency.Code} - ${currency.Name}`;
        select.appendChild(option);
    }
}

// Kick off currency loading as soon as the page script loads.
loadCurrencies();

// Debounce timer: waits 400 milliseconds after the user stops typing before calling
// the server, preventing unnecessary API requests on every single keystroke.
let debounceTimer;

function scheduleConvert() {
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(convert, 400);
}

/**
 * Reads the current amount and currency selections, calls GET /convert on the
 * Go server, validates the returned JSON, displays the result rounded to 2
 * decimal places, and records successful conversions in history.
 */
async function convert() {
    const amount = document.getElementById('amount').value.trim();
    const from = document.getElementById('from').value;
    const to = document.getElementById('to').value;
    const resultDiv = document.getElementById('result');

    // Clear the display if any required field is still empty.
    if (!amount || !from || !to) {
        resultDiv.textContent = '';
        return;
    }

    // Safely encode query parameters so special characters cannot break the URL.
    const query = `amount=${encodeURIComponent(amount)}&from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`;

    try {
        const response = await fetch(`/convert?${query}`);

        if (!response.ok) {
            // Show the server's plain-English validation message when available.
            const serverMessage = (await response.text()).trim();
            resultDiv.textContent = serverMessage || 'Conversion failed';
            return;
        }

        const data = await response.json();

        // Guard against unexpected or non-numeric responses before calling .toFixed(2).
        if (!data || typeof data.Result !== 'number' || !Number.isFinite(data.Result)) {
            resultDiv.textContent = 'Unexpected conversion result from server';
            return;
        }

        const result = data.Result.toFixed(2);
        resultDiv.textContent = `${amount} ${from} = ${result} ${to}`;

        saveToHistory({ amount, from, to, result });
    } catch (error) {
        resultDiv.textContent = 'Network error while converting currency';
    }
}

// Automatically trigger a debounced conversion whenever the amount or currencies change.
document.getElementById('amount').addEventListener('input', scheduleConvert);
document.getElementById('from').addEventListener('change', scheduleConvert);
document.getElementById('to').addEventListener('change', scheduleConvert);

/* --------------------------------------------------------------------------
 * Conversion History (persisted locally in the user's browser via localStorage)
 * -------------------------------------------------------------------------- */

/**
 * Reads the saved conversion history array from localStorage (returns [] if none exists).
 */
function loadHistory() {
    const raw = localStorage.getItem('history');
    return raw ? JSON.parse(raw) : [];
}

/**
 * Adds a new conversion entry to the front of the history list, keeping at most 5 items.
 */
function saveToHistory(entry) {
    const history = loadHistory();
    history.unshift(entry); // Insert newest conversion at the top
    if (history.length > 5) {
        history.pop(); // Remove the oldest entry once more than 5 exist
    }
    localStorage.setItem('history', JSON.stringify(history));
    renderHistory();
}

/**
 * Redraws the #history-list container in the page from saved localStorage entries.
 */
function renderHistory() {
    const history = loadHistory();
    const historyList = document.getElementById('history-list');
    historyList.innerHTML = '';

    for (const entry of history) {
        const item = document.createElement('div');
        item.textContent = `${entry.amount} ${entry.from} = ${entry.result} ${entry.to}`;
        historyList.appendChild(item);
    }
}

// Render any previously saved history immediately on page load.
renderHistory();

/* --------------------------------------------------------------------------
 * Favorite Currency Pairs (up to 3 quick-load slots saved in localStorage)
 * -------------------------------------------------------------------------- */

/**
 * Loads the 3-slot favorites array from localStorage (defaults to 3 empty slots).
 */
function loadFavorites() {
    const raw = localStorage.getItem('favorites');
    return raw ? JSON.parse(raw) : [null, null, null];
}

/**
 * Saves the 3-slot favorites array back to localStorage.
 */
function saveFavorites(favorites) {
    localStorage.setItem('favorites', JSON.stringify(favorites));
}

/**
 * Applies saved favorite currency pairs back onto the 3 favorite dropdown rows.
 */
function loadFavoritesIntoDropdowns() {
    const favorites = loadFavorites();

    document.querySelectorAll('.fav-from').forEach(select => {
        const index = select.dataset.index;
        if (favorites[index]) select.value = favorites[index].from;
    });

    document.querySelectorAll('.fav-to').forEach(select => {
        const index = select.dataset.index;
        if (favorites[index]) select.value = favorites[index].to;
    });
}

/**
 * Saves the currently selected From/To pair for a specific favorite slot (0, 1, or 2).
 */
function saveFavoriteRow(index) {
    const fromSelect = document.querySelector(`.fav-from[data-index="${index}"]`);
    const toSelect = document.querySelector(`.fav-to[data-index="${index}"]`);

    const favorites = loadFavorites();
    favorites[index] = { from: fromSelect.value, to: toSelect.value };
    saveFavorites(favorites);
}

// Persist changes whenever a user updates any favorite currency dropdown.
document.querySelectorAll('.fav-from, .fav-to').forEach(select => {
    select.addEventListener('change', () => saveFavoriteRow(select.dataset.index));
});

// Clicking "Load" copies that favorite pair into the main converter and runs a conversion.
document.querySelectorAll('.fav-load').forEach(button => {
    button.addEventListener('click', () => {
        const index = button.dataset.index;
        const favorites = loadFavorites();
        const pair = favorites[index];
        if (!pair) return;

        document.getElementById('from').value = pair.from;
        document.getElementById('to').value = pair.to;
        convert();
    });
});
