// Minimal JavaScript for copy functionality and search
document.addEventListener('DOMContentLoaded', function() {
    // Copy button functionality
    document.querySelectorAll('.copy-btn').forEach(button => {
        button.addEventListener('click', function() {
            const command = this.getAttribute('data-command');
            copyToClipboard(command, this);
        });
    });

    // Search functionality
    const searchForm = document.getElementById('search-form');
    const searchInput = document.getElementById('search-input');
    const searchResults = document.getElementById('search-results');

    if (searchForm && searchInput && searchResults) {
        let searchTimeout;

        searchInput.addEventListener('input', function() {
            clearTimeout(searchTimeout);
            const query = this.value.trim();
            
            if (query.length < 2) {
                searchResults.innerHTML = '';
                searchResults.style.display = 'none';
                return;
            }

            searchTimeout = setTimeout(() => {
                performSearch(query);
            }, 300);
        });

        searchForm.addEventListener('submit', function(e) {
            e.preventDefault();
            const query = searchInput.value.trim();
            if (query.length >= 2) {
                performSearch(query);
            }
        });
    }

    async function performSearch(query) {
        try {
            searchResults.innerHTML = '<div class="search-loading">searching...</div>';
            searchResults.style.display = 'block';

            const response = await fetch(`/api/search?q=${encodeURIComponent(query)}&limit=10`);
            const packages = await response.json();

            if (packages.length === 0) {
                searchResults.innerHTML = '<div class="search-no-results">no packages found</div>';
                return;
            }

            const resultsHTML = packages.map(pkg => `
                <div class="search-result">
                    <div><a href="/packages/${pkg.name}">${pkg.name}</a></div>
                    <div>${pkg.description}</div>
                    <div>v${pkg.latest} | ${pkg.downloads} downloads</div>
                    <span class="install-command">cupertino install ${pkg.name}</span>
                    <button class="copy-btn" data-command="cupertino install ${pkg.name}">copy</button>
                </div>
            `).join('');

            searchResults.innerHTML = resultsHTML;

            // Re-attach copy button listeners
            searchResults.querySelectorAll('.copy-btn').forEach(button => {
                button.addEventListener('click', function() {
                    const command = this.getAttribute('data-command');
                    copyToClipboard(command, this);
                });
            });

        } catch (error) {
            console.error('Search error:', error);
            searchResults.innerHTML = '<div class="search-error">search failed</div>';
        }
    }

    function copyToClipboard(text, button) {
        if (navigator.clipboard && window.isSecureContext) {
            navigator.clipboard.writeText(text).then(() => {
                showCopyFeedback(button);
            }).catch(err => {
                fallbackCopyToClipboard(text, button);
            });
        } else {
            fallbackCopyToClipboard(text, button);
        }
    }

    function fallbackCopyToClipboard(text, button) {
        const textArea = document.createElement('textarea');
        textArea.value = text;
        textArea.style.position = 'fixed';
        textArea.style.left = '-999999px';
        document.body.appendChild(textArea);
        textArea.focus();
        textArea.select();

        try {
            document.execCommand('copy');
            showCopyFeedback(button);
        } catch (err) {
            showCopyFeedback(button, false);
        }

        document.body.removeChild(textArea);
    }

    function showCopyFeedback(button, success = true) {
        const originalText = button.textContent;
        button.textContent = success ? 'copied' : 'failed';
        
        setTimeout(() => {
            button.textContent = originalText;
        }, 1000);
    }

    // Close search results when clicking outside
    document.addEventListener('click', function(e) {
        if (searchResults && searchForm && !searchForm.contains(e.target)) {
            setTimeout(() => {
                searchResults.style.display = 'none';
            }, 200);
        }
    });
});