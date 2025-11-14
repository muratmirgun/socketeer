/**
 * Navigation Module
 * Handles sidebar navigation, endpoint tree, and deep linking
 */

(function() {
    'use strict';

    let apiSpec = null;
    let expandedGroups = new Set();
    let currentEndpoint = null;

    /**
     * Initialize navigation
     */
    function init(spec) {
        apiSpec = spec;
        renderNavigation();
        setupSidebarToggle();
        handleDeepLink();
    }

    /**
     * Render navigation tree
     */
    function renderNavigation() {
        const navContainer = document.getElementById('sidebar-nav');
        if (!navContainer) return;

        const sections = [];

        // REST API Section
        if (apiSpec.openapi && apiSpec.openapi.paths) {
            sections.push(renderRESTSection());
        }

        // WebSocket Section
        if (apiSpec.websocket && apiSpec.websocket.endpoints) {
            sections.push(renderWebSocketSection());
        }

        navContainer.innerHTML = sections.join('');
        attachNavigationHandlers();
    }

    /**
     * Render REST API navigation section
     */
    function renderRESTSection() {
        const paths = apiSpec.openapi.paths;
        const groupedPaths = groupPathsByTag(paths);

        let html = '<div class="nav-section">';
        html += '<div class="nav-section-header">REST API</div>';

        for (const [tag, endpoints] of Object.entries(groupedPaths)) {
            const groupId = `rest-${sanitizeId(tag)}`;
            html += `
                <div class="nav-group">
                    <div class="nav-group-header" data-group="${groupId}">
                        <span class="nav-group-icon">▶</span>
                        <span class="nav-group-title">${escapeHtml(tag)}</span>
                        <span class="nav-group-count">${endpoints.length}</span>
                    </div>
                    <div class="nav-group-items" id="${groupId}">
                        ${endpoints.map(ep => renderRESTNavItem(ep)).join('')}
                    </div>
                </div>
            `;
        }

        html += '</div>';
        return html;
    }

    /**
     * Render WebSocket navigation section
     */
    function renderWebSocketSection() {
        const endpoints = apiSpec.websocket.endpoints;
        const groupedEndpoints = groupWebSocketsByTag(endpoints);

        let html = '<div class="nav-section">';
        html += '<div class="nav-section-header">WebSocket</div>';

        for (const [tag, endpoints] of Object.entries(groupedEndpoints)) {
            const groupId = `ws-${sanitizeId(tag)}`;
            html += `
                <div class="nav-group">
                    <div class="nav-group-header" data-group="${groupId}">
                        <span class="nav-group-icon">▶</span>
                        <span class="nav-group-title">${escapeHtml(tag)}</span>
                        <span class="nav-group-count">${endpoints.length}</span>
                    </div>
                    <div class="nav-group-items" id="${groupId}">
                        ${endpoints.map(ep => renderWSNavItem(ep)).join('')}
                    </div>
                </div>
            `;
        }

        html += '</div>';
        return html;
    }

    /**
     * Render REST endpoint navigation item
     */
    function renderRESTNavItem(endpoint) {
        const endpointId = `rest-${sanitizeId(endpoint.path)}-${endpoint.method}`;
        return `
            <a href="#${endpointId}" class="nav-item" data-endpoint="${endpointId}">
                <span class="nav-item-method method-${endpoint.method.toLowerCase()}">${endpoint.method}</span>
                <span class="nav-item-path">${escapeHtml(endpoint.path)}</span>
            </a>
        `;
    }

    /**
     * Render WebSocket endpoint navigation item
     */
    function renderWSNavItem(endpoint) {
        const endpointId = `ws-${sanitizeId(endpoint.path)}`;
        return `
            <a href="#${endpointId}" class="nav-item" data-endpoint="${endpointId}">
                <span class="nav-item-method method-ws">WS</span>
                <span class="nav-item-path">${escapeHtml(endpoint.path)}</span>
            </a>
        `;
    }

    /**
     * Group REST paths by tag
     */
    function groupPathsByTag(paths) {
        const grouped = {};

        for (const [path, pathItem] of Object.entries(paths)) {
            for (const [method, operation] of Object.entries(pathItem)) {
                if (typeof operation !== 'object' || !operation) continue;

                const tags = operation.tags || ['Untagged'];
                tags.forEach(tag => {
                    if (!grouped[tag]) grouped[tag] = [];
                    grouped[tag].push({ path, method: method.toUpperCase(), operation });
                });
            }
        }

        return grouped;
    }

    /**
     * Group WebSocket endpoints by tag
     */
    function groupWebSocketsByTag(endpoints) {
        const grouped = {};

        endpoints.forEach(endpoint => {
            const tags = endpoint.tags || ['Untagged'];
            tags.forEach(tag => {
                if (!grouped[tag]) grouped[tag] = [];
                grouped[tag].push(endpoint);
            });
        });

        return grouped;
    }

    /**
     * Attach event handlers to navigation elements
     */
    function attachNavigationHandlers() {
        // Group toggle handlers
        document.querySelectorAll('.nav-group-header').forEach(header => {
            header.addEventListener('click', function() {
                const groupId = this.getAttribute('data-group');
                toggleGroup(groupId);
            });
        });

        // Endpoint click handlers
        document.querySelectorAll('.nav-item').forEach(item => {
            item.addEventListener('click', function(e) {
                e.preventDefault();
                const endpointId = this.getAttribute('data-endpoint');
                navigateToEndpoint(endpointId);
            });
        });
    }

    /**
     * Toggle navigation group
     */
    function toggleGroup(groupId) {
        const groupItems = document.getElementById(groupId);
        const groupHeader = document.querySelector(`[data-group="${groupId}"]`);
        const icon = groupHeader?.querySelector('.nav-group-icon');

        if (!groupItems) return;

        if (expandedGroups.has(groupId)) {
            expandedGroups.delete(groupId);
            groupItems.classList.remove('open');
            if (icon) icon.classList.remove('open');
        } else {
            expandedGroups.add(groupId);
            groupItems.classList.add('open');
            if (icon) icon.classList.add('open');
        }
    }

    /**
     * Navigate to specific endpoint
     */
    function navigateToEndpoint(endpointId) {
        // Update active state
        document.querySelectorAll('.nav-item').forEach(item => {
            item.classList.remove('active');
        });
        const activeItem = document.querySelector(`[data-endpoint="${endpointId}"]`);
        if (activeItem) {
            activeItem.classList.add('active');
        }

        // Update URL hash
        window.location.hash = endpointId;

        // Trigger content update
        currentEndpoint = endpointId;
        if (window.ContentManager) {
            window.ContentManager.showEndpoint(endpointId);
        }

        // Close sidebar on mobile
        closeSidebarOnMobile();
    }

    /**
     * Handle deep linking from URL hash
     */
    function handleDeepLink() {
        const hash = window.location.hash.slice(1);
        if (hash) {
            // Expand parent group
            const groupMatch = hash.match(/^(rest|ws)-/);
            if (groupMatch) {
                const parts = hash.split('-');
                if (parts.length >= 2) {
                    const groupId = `${parts[0]}-${parts[1]}`;
                    expandedGroups.add(groupId);
                    const groupItems = document.getElementById(groupId);
                    if (groupItems) groupItems.classList.add('open');
                }
            }

            // Navigate to endpoint
            setTimeout(() => navigateToEndpoint(hash), 100);
        } else {
            // Show first endpoint by default
            const firstEndpoint = document.querySelector('.nav-item');
            if (firstEndpoint) {
                const endpointId = firstEndpoint.getAttribute('data-endpoint');
                navigateToEndpoint(endpointId);
            }
        }
    }

    /**
     * Setup sidebar toggle for mobile
     */
    function setupSidebarToggle() {
        const sidebar = document.getElementById('sidebar');
        const toggleBtn = document.getElementById('sidebar-toggle');
        const closeBtn = document.getElementById('sidebar-close');

        if (toggleBtn) {
            toggleBtn.addEventListener('click', () => {
                sidebar?.classList.add('open');
            });
        }

        if (closeBtn) {
            closeBtn.addEventListener('click', () => {
                sidebar?.classList.remove('open');
            });
        }
    }

    /**
     * Close sidebar on mobile after navigation
     */
    function closeSidebarOnMobile() {
        if (window.innerWidth <= 768) {
            const sidebar = document.getElementById('sidebar');
            sidebar?.classList.remove('open');
        }
    }

    /**
     * Utility: Sanitize ID
     */
    function sanitizeId(str) {
        return str.replace(/[^a-zA-Z0-9-_]/g, '-').toLowerCase();
    }

    /**
     * Utility: Escape HTML
     */
    function escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // Export
    window.NavigationManager = {
        init,
        navigateToEndpoint,
        getCurrentEndpoint: () => currentEndpoint
    };
})();
