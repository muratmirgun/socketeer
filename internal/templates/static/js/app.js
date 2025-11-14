/**
 * Main Application Module
 * Initializes and coordinates all modules
 */

(function() {
    'use strict';

    let apiSpec = null;

    /**
     * Initialize the application
     */
    async function init() {
        try {
            // Load API specification
            apiSpec = await loadAPISpec();

            // Initialize modules
            window.RESTDocs.init(apiSpec);
            window.WebSocketDocs.init(apiSpec);
            window.RESTPlayground.init(apiSpec);
            window.WSPlayground.init(apiSpec);
            window.NavigationManager.init(apiSpec);
            window.SearchManager.init(apiSpec);

            // Render header
            renderHeader();

            // Apply syntax highlighting
            applySyntaxHighlighting();

        } catch (error) {
            console.error('Failed to initialize application:', error);
            showError('Failed to load API documentation. Please try again later.');
        }
    }

    /**
     * Load API specification from server
     */
    async function loadAPISpec() {
        try {
            // Try to load combined spec first
            const response = await fetch('/api/spec');
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }

            const spec = await response.json();
            return spec;
        } catch (error) {
            console.error('Error loading API spec:', error);
            throw error;
        }
    }

    /**
     * Render application header
     */
    function renderHeader() {
        const headerInfo = document.getElementById('header-info');
        if (!headerInfo) return;

        const info = apiSpec.info || {};
        
        headerInfo.innerHTML = `
            <div class="header-content">
                <div>
                    <h1 class="header-title">${escapeHtml(info.title || 'API Documentation')}</h1>
                    ${info.description ? `<p class="header-description">${escapeHtml(info.description)}</p>` : ''}
                    <div class="header-meta">
                        ${info.version ? `<span class="meta-item">Version: ${escapeHtml(info.version)}</span>` : ''}
                        ${info.contact?.email ? `<span class="meta-item">Contact: ${escapeHtml(info.contact.email)}</span>` : ''}
                    </div>
                </div>
            </div>
        `;
    }

    /**
     * Show error message
     */
    function showError(message) {
        const contentBody = document.getElementById('content-body');
        if (contentBody) {
            contentBody.innerHTML = `
                <div class="error-container">
                    <div class="error-icon">⚠️</div>
                    <h2 class="error-title">Error</h2>
                    <p class="error-message">${escapeHtml(message)}</p>
                </div>
            `;
        }
    }

    /**
     * Apply syntax highlighting to code blocks
     */
    function applySyntaxHighlighting() {
        // Use MutationObserver to highlight code blocks as they're added
        const observer = new MutationObserver(function(mutations) {
            mutations.forEach(function(mutation) {
                mutation.addedNodes.forEach(function(node) {
                    if (node.nodeType === 1) { // Element node
                        highlightCodeBlocks(node);
                    }
                });
            });
        });

        // Observe content body for changes
        const contentBody = document.getElementById('content-body');
        if (contentBody) {
            observer.observe(contentBody, {
                childList: true,
                subtree: true
            });
        }
    }

    /**
     * Highlight code blocks in a container
     */
    function highlightCodeBlocks(container) {
        const codeBlocks = container.querySelectorAll('pre code');
        codeBlocks.forEach(block => {
            if (!block.classList.contains('highlighted')) {
                highlightJSON(block);
                block.classList.add('highlighted');
                addCopyButton(block);
            }
        });
    }

    /**
     * Simple JSON syntax highlighting
     */
    function highlightJSON(element) {
        const text = element.textContent;
        
        try {
            // Try to parse as JSON
            JSON.parse(text);
            
            // Apply syntax highlighting
            const highlighted = text
                .replace(/("(\\u[a-zA-Z0-9]{4}|\\[^u]|[^\\"])*"(\s*:)?)/g, function(match) {
                    if (/:$/.test(match)) {
                        // Property key
                        return `<span class="json-key">${match}</span>`;
                    } else {
                        // String value
                        return `<span class="json-string">${match}</span>`;
                    }
                })
                .replace(/\b(true|false|null)\b/g, '<span class="json-boolean">$1</span>')
                .replace(/\b(-?\d+\.?\d*)\b/g, '<span class="json-number">$1</span>');
            
            element.innerHTML = highlighted;
        } catch (e) {
            // Not valid JSON, leave as is
        }
    }

    /**
     * Add copy button to code block
     */
    function addCopyButton(codeElement) {
        const pre = codeElement.parentElement;
        if (!pre || pre.querySelector('.copy-button')) return;

        const button = document.createElement('button');
        button.className = 'copy-button';
        button.innerHTML = '📋';
        button.title = 'Copy to clipboard';
        
        button.addEventListener('click', function() {
            const text = codeElement.textContent;
            copyToClipboard(text);
            
            // Show feedback
            button.innerHTML = '✓';
            button.classList.add('copied');
            setTimeout(() => {
                button.innerHTML = '📋';
                button.classList.remove('copied');
            }, 2000);
        });

        pre.style.position = 'relative';
        pre.appendChild(button);
    }

    /**
     * Copy text to clipboard
     */
    function copyToClipboard(text) {
        if (navigator.clipboard && navigator.clipboard.writeText) {
            navigator.clipboard.writeText(text).catch(err => {
                console.error('Failed to copy:', err);
                fallbackCopy(text);
            });
        } else {
            fallbackCopy(text);
        }
    }

    /**
     * Fallback copy method
     */
    function fallbackCopy(text) {
        const textarea = document.createElement('textarea');
        textarea.value = text;
        textarea.style.position = 'fixed';
        textarea.style.opacity = '0';
        document.body.appendChild(textarea);
        textarea.select();
        
        try {
            document.execCommand('copy');
        } catch (err) {
            console.error('Fallback copy failed:', err);
        }
        
        document.body.removeChild(textarea);
    }

    /**
     * Escape HTML
     */
    function escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // Content Manager - handles displaying endpoint documentation
    window.ContentManager = {
        showEndpoint: function(endpointId) {
            const contentBody = document.getElementById('content-body');
            if (!contentBody) return;

            let html = '';
            
            if (endpointId.startsWith('rest-')) {
                html = window.RESTDocs.renderEndpoint(endpointId);
            } else if (endpointId.startsWith('ws-')) {
                html = window.WebSocketDocs.renderEndpoint(endpointId);
            }

            contentBody.innerHTML = html;

            // Highlight code blocks
            highlightCodeBlocks(contentBody);

            // Scroll to top
            contentBody.scrollTop = 0;
        }
    };

    // Initialize on DOM ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();
