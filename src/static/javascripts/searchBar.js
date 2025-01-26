class SearchHandler {
    constructor() {
        this.searchInput = document.getElementById('searchInput');
        this.suggestionsContainer = document.getElementById('suggestions');
        this.setupEventListeners();
    }

    setupEventListeners() {
        // Input event with debounce
        this.searchInput.addEventListener('input', this.debounce((e) => {
            this.fetchSuggestions(e.target.value);
        }, 300));

        // Enter key handling
        this.searchInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.performSearch(e.target.value);
            }
        });

        // Click outside to close suggestions
        document.addEventListener('click', (e) => {
            if (!this.searchInput.contains(e.target) && !this.suggestionsContainer.contains(e.target)) {
                this.suggestionsContainer.style.display = 'none';
            }
        });

        // Suggestion click handling
        this.suggestionsContainer.addEventListener('click', (e) => {
            e.preventDefault();
            const suggestionItem = e.target.closest('.suggestion-item');
            if (suggestionItem) {
                window.location.href = suggestionItem.href;
            }
        });
    }

    debounce(func, wait) {
        let timeout;
        return function(...args) {
            clearTimeout(timeout);
            timeout = setTimeout(() => func.apply(this, args), wait);
        };
    }

    async fetchSuggestions(query) {
        if (!query.trim()) {
            this.suggestionsContainer.style.display = 'none';
            return;
        }

        try {
            const response = await fetch(`/suggest?q=${encodeURIComponent(query)}`);
            if (!response.ok) throw new Error('Network response was not ok');
            const suggestions = await response.json();
            this.displaySuggestions(suggestions);
        } catch (error) {
            console.error('Error fetching suggestions:', error);
        }
    }

    displaySuggestions(suggestions) {
        if (!suggestions.length) {
            this.suggestionsContainer.style.display = 'none';
            return;
        }

        this.suggestionsContainer.innerHTML = suggestions.map(suggestion => `
            <a href="${suggestion.url}" class="suggestion-item">
                <span class="suggestion-text">${suggestion.text}</span>
                <span class="suggestion-type">${suggestion.type}</span>
            </a>
        `).join('');

        this.suggestionsContainer.style.display = 'block';
    }

    performSearch(query) {
        window.location.href = `/search?q=${encodeURIComponent(query)}`;
    }
}

// Initialize search handler when the DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    new SearchHandler();
});