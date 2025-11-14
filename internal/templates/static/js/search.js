/**
 * Search Module
 * Handles endpoint search and filtering functionality
 */

(function() {
    'use strict';

    let apiSpec = null;
    let searchIndex = [];
    let searchInput = null;

    /**
     * Initialize search functionality
     */
    function init(spec) {
        apiSpec = spec;
        buildSearchIndex();
        setupSearchInput();
    }

    /**
     * Build search index from API spec
     */
    function buildSearchIndex() {
        searchIndex = [];

        // Index REST endpoints
        if (apiSpec.openapi && apiSpec.openapi.paths) {
            for (const [path, pathItem] of Object.entries(apiSpec.openapi.paths)) {
                for (const [method, operation] of Object.entries(pathItem)) {
                    if (typeof operation !== 'object' || !operation) continue;

                    const endpointId = `rest-${sanitizeId(path)}-${method}`;
                    searchIndex.push({
                        id: endpointId,
                        type: 'rest',
                        method: method.toUpperCase(),
                        path: path,
                        summary: operation.summary || '',
                        description: operation.description || '',
                        tags: operation.tags || [],
                        searchText: buildSearchText(path, method, operation)
                    });
                }
            }
        }

        // Index WebSocket endpoints
        if (apiSpec.websocket && apiSpec.websocket.endpoints) {
            apiSpec.websocket.endpoints.forEach(endpoint => {
                const endpointId = `ws-${sanitizeId(endpoint.path)}`;
                searchIndex.push({
                    id: endpointId,
                    type: 'websocket',
                    method: 'WS',
                    path: endpoint.path,
                    summary: endpoint.name || '',
                    description: endpoint.description || '',
                    tags: endpoint.tags || [],
                    searchText: buildSearchText(endpoint.path, 'ws', endpoint)
                });
            });
        }
    }

    /**
     * Build searchable text for an endpoint
     */
    function buildSearchText(path, method, data) {
        const parts = [
            path,
            method,
            data.summary || '',
            data.description || '',
            data.name || '',
            ...(data.tags || [])
        ];
        return parts.join(' ').toLowerCase();
    }

    /**
     * Setup search input event handlers
     */
    function setupSearchInput() {
        searchInput = document.getElementById('search-input');
        if (!searchInput) return;

        let debounceTimer;
        searchInput.addEventListener('input', function() {
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(() => {
                performSearch(this.value);
            }, 300);
        });

        // Clear search on escape
        searchInput.addEventListener('keydown', function(e) {
            if (e.key === 'Escape') {
                this.value = '';
                performSearch('');
            }
        });
    }

    /**
     * Perform search and update navigation
     */
    function performSearch(query) {
        const trimmedQuery = query.trim().toLowerCase();

        if (!trimmedQuery) {
            // Show all endpoints
            showAllEndpoints();
            return;
        }

        // Search endpoints
        const results = searchIndex.filter(item => {
            return item.searchText.includes(trimmedQuery);
        });

        // Update navigation display
        updateNavigationWithResults(results);
    }

    /**
     * Show all endpoints (clear search)
     */
    function showAllEndpoints() {
        document.querySelectorAll('.nav-item').forEach(item => {
            item.style.display = '';
        });

        document.querySelectorAll('.nav-group').forEach(group => {
            group.style.display = '';
        });

        // Update group counts
        updateGroupCounts();
    }

    /**
     * Update navigation with search results
     */
    function updateNavigationWithResults(results) {
        const resultIds = new Set(results.map(r => r.id));

        // Hide/show nav items based on results
        document.querySelectorAll('.nav-item').forEach(item => {
            const endpointId = item.getAttribute('data-endpoint');
            if (resultIds.has(endpointId)) {
                item.style.display = '';
                // Expand parent group
                const groupId = getGroupIdForEndpoint(endpointId);
                if (groupId) {
                    expandGroup(groupId);
                }
            } else {
                item.style.display = 'none';
            }
        });

        // Hide empty groups
        document.querySelectorAll('.nav-group').forEach(group => {
            const groupItems = group.querySelector('.nav-group-items');
            const visibleItems = groupItems?.querySelectorAll('.nav-item:not([style*="display: none"])');
            
            if (!visibleItems || visibleItems.length === 0) {
                group.style.display = 'none';
            } else {
                group.style.display = '';
            }
        });

        // Update group counts
        updateGroupCounts();

        // Show "no results" message if needed
        if (results.length === 0) {
            showNoResults();
        } else {
            hideNoResults();
        }
    }

    /**
     * Get group ID for an endpoint
     */
    function getGroupIdForEndpoint(endpointId) {
        const item = document.querySelector(`[data-endpoint="${endpointId}"]`);
        if (!item) return null;

        const groupItems = item.closest('.nav-group-items');
        return groupItems?.id || null;
    }

    /**
     * Expand a navigation group
     */
    function expandGroup(groupId) {
        const groupItems = document.getElementById(groupId);
        const groupHeader = document.querySelector(`[data-group="${groupId}"]`);
        const icon = groupHeader?.querySelector('.nav-group-icon');

        if (groupItems && !groupItems.classList.contains('open')) {
            groupItems.classList.add('open');
            if (icon) icon.classList.add('open');
        }
    }

    /**
     * Update group counts
     */
    function updateGroupCounts() {
        document.querySelectorAll('.nav-group').forEach(group => {
            const groupItems = group.querySelector('.nav-group-items');
            const visibleItems = groupItems?.querySelectorAll('.nav-item:not([style*="display: none"])');
            const count = visibleItems?.length || 0;

            const countElement = group.querySelector('.nav-group-count');
            if (countElement) {
                countElement.textContent = count;
            }
        });
    }

    /**
     * Show "no results" message
     */
    function showNoResults() {
        let noResultsEl = document.getElementById('search-no-results');
        
        if (!noResultsEl) {
            noResultsEl = document.createElement('div');
            noResultsEl.id = 'search-no-results';
            noResultsEl.className = 'search-no-results';
            noResultsEl.innerHTML = `
                <div class="no-results-icon">🔍</div>
                <p class="no-results-text">No endpoints found</p>
                <p class="no-results-hint">Try a different search term</p>
            `;
            
            const navContainer = document.getElementById('sidebar-nav');
            if (navContainer) {
                navContainer.appendChild(noResultsEl);
            }
        }

        noResultsEl.style.display = 'block';
    }

    /**
     * Hide "no results" message
     */
    function hideNoResults() {
        const noResultsEl = document.getElementById('search-no-results');
        if (noResultsEl) {
            noResultsEl.style.display = 'none';
        }
    }

    /**
     * Filter by tag
     */
    function filterByTag(tag) {
        if (searchInput) {
            searchInput.value = tag;
            performSearch(tag);
        }
    }

    /**
     * Clear search
     */
    function clearSearch() {
        if (searchInput) {
            searchInput.value = '';
            performSearch('');
        }
    }

    /**
     * Utility: Sanitize ID
     */
    function sanitizeId(str) {
        return str.replace(/[^a-zA-Z0-9-_]/g, '-').toLowerCase();
    }

    // Export
    window.SearchManager = {
        init,
        filterByTag,
        clearSearch,
        performSearch
    };
})();
