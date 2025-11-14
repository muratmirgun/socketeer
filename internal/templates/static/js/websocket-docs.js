/**
 * WebSocket Documentation Module
 * Handles rendering of WebSocket endpoint documentation
 */

(function() {
    'use strict';

    let apiSpec = null;

    /**
     * Initialize WebSocket documentation
     */
    function init(spec) {
        apiSpec = spec;
    }

    /**
     * Render WebSocket endpoint documentation
     */
    function renderEndpoint(endpointId) {
        const path = endpointId.replace('ws-', '').replace(/-/g, '/');
        const endpoint = findEndpoint('/' + path);

        if (!endpoint) {
            return '<div class="error">WebSocket endpoint not found</div>';
        }

        return `
            <div class="ws-container">
                ${renderWSHeader(endpoint)}
                ${renderWSDescription(endpoint)}
                ${renderWSConnectionParams(endpoint)}
                ${renderWSMessages(endpoint)}
                ${renderWSLifecycle(endpoint)}
                ${renderWSSecurity(endpoint)}
            </div>
        `;
    }

    /**
     * Find endpoint by path
     */
    function findEndpoint(path) {
        if (!apiSpec.websocket || !apiSpec.websocket.endpoints) return null;
        return apiSpec.websocket.endpoints.find(ep => ep.path === path);
    }

    /**
     * Render WebSocket header
     */
    function renderWSHeader(endpoint) {
        const endpointId = 'ws-' + endpoint.path.replace(/^\//, '').replace(/\//g, '-');
        
        return `
            <div class="ws-header">
                <div class="ws-title-row">
                    <span class="ws-badge">WebSocket</span>
                    <code class="ws-path">${escapeHtml(endpoint.path)}</code>
                    <button class="btn-try-it" onclick="window.WebSocketDocs.openPlayground('${endpointId}')">
                        Try it →
                    </button>
                </div>
                ${endpoint.name ? `<h2 class="ws-name">${escapeHtml(endpoint.name)}</h2>` : ''}
                ${endpoint.tags ? `
                    <div class="ws-tags">
                        ${endpoint.tags.map(tag => `<span class="tag">${escapeHtml(tag)}</span>`).join('')}
                    </div>
                ` : ''}
            </div>
        `;
    }

    /**
     * Open WebSocket playground
     */
    function openPlayground(endpointId) {
        const contentBody = document.getElementById('content-body');
        if (!contentBody) return;

        const html = window.WSPlayground.renderPlayground(endpointId);
        contentBody.innerHTML = html;

        // Scroll to top
        contentBody.scrollTop = 0;
    }

    /**
     * Render WebSocket description
     */
    function renderWSDescription(endpoint) {
        if (!endpoint.description) return '';

        return `
            <div class="ws-section">
                <h3 class="section-title">Description</h3>
                <div class="section-content">
                    <p class="description">${escapeHtml(endpoint.description)}</p>
                </div>
            </div>
        `;
    }

    /**
     * Render connection parameters
     */
    function renderWSConnectionParams(endpoint) {
        const params = endpoint.connectionParams || [];
        if (params.length === 0) return '';

        return `
            <div class="ws-section">
                <h3 class="section-title">Connection Parameters</h3>
                <div class="param-list">
                    ${params.map(param => renderConnectionParam(param)).join('')}
                </div>
            </div>
        `;
    }

    /**
     * Render single connection parameter
     */
    function renderConnectionParam(param) {
        return `
            <div class="param-item">
                <div class="param-header">
                    <code class="param-name">${escapeHtml(param.name)}</code>
                    ${param.required ? '<span class="badge-required">required</span>' : '<span class="badge-optional">optional</span>'}
                    <span class="param-type">${escapeHtml(param.type || 'string')}</span>
                    <span class="param-in">in: ${escapeHtml(param.in || 'query')}</span>
                </div>
                ${param.description ? `<p class="param-description">${escapeHtml(param.description)}</p>` : ''}
            </div>
        `;
    }

    /**
     * Render WebSocket messages
     */
    function renderWSMessages(endpoint) {
        const messages = endpoint.messages || [];
        if (messages.length === 0) return '';

        // Group messages by type
        const sendMessages = messages.filter(m => m.direction === 'send' || m.direction === 'bidirectional');
        const receiveMessages = messages.filter(m => m.direction === 'receive' || m.direction === 'bidirectional');

        return `
            <div class="ws-section">
                <h3 class="section-title">Messages</h3>
                
                ${sendMessages.length > 0 ? `
                    <div class="message-group">
                        <h4 class="message-group-title">
                            <span class="direction-indicator direction-send">→</span>
                            Client to Server
                        </h4>
                        <div class="message-list">
                            ${sendMessages.map(msg => renderMessage(msg, 'send')).join('')}
                        </div>
                    </div>
                ` : ''}

                ${receiveMessages.length > 0 ? `
                    <div class="message-group">
                        <h4 class="message-group-title">
                            <span class="direction-indicator direction-receive">←</span>
                            Server to Client
                        </h4>
                        <div class="message-list">
                            ${receiveMessages.map(msg => renderMessage(msg, 'receive')).join('')}
                        </div>
                    </div>
                ` : ''}
            </div>
        `;
    }

    /**
     * Render single message
     */
    function renderMessage(message, direction) {
        const isBidirectional = message.direction === 'bidirectional';

        return `
            <div class="message-item">
                <div class="message-header">
                    <div class="message-title-row">
                        <code class="message-type">${escapeHtml(message.type)}</code>
                        ${isBidirectional ? '<span class="badge-bidirectional">↔ Bidirectional</span>' : ''}
                    </div>
                    ${message.description ? `<p class="message-description">${escapeHtml(message.description)}</p>` : ''}
                </div>
                
                <div class="message-content">
                    ${message.schema ? `
                        <div class="message-schema">
                            <h5 class="schema-title">Schema</h5>
                            <pre class="code-block"><code>${JSON.stringify(message.schema, null, 2)}</code></pre>
                        </div>
                    ` : ''}
                    
                    ${message.example ? `
                        <div class="message-example">
                            <h5 class="example-title">Example</h5>
                            <pre class="code-block"><code>${JSON.stringify(message.example, null, 2)}</code></pre>
                        </div>
                    ` : ''}
                </div>
            </div>
        `;
    }

    /**
     * Render lifecycle events
     */
    function renderWSLifecycle(endpoint) {
        const lifecycle = endpoint.lifecycle || {};
        const hasLifecycle = lifecycle.onConnect || lifecycle.onDisconnect || lifecycle.onError;

        if (!hasLifecycle) return '';

        return `
            <div class="ws-section">
                <h3 class="section-title">Lifecycle Events</h3>
                <div class="lifecycle-list">
                    ${lifecycle.onConnect ? renderLifecycleEvent('Connect', lifecycle.onConnect) : ''}
                    ${lifecycle.onDisconnect ? renderLifecycleEvent('Disconnect', lifecycle.onDisconnect) : ''}
                    ${lifecycle.onError ? renderLifecycleEvent('Error', lifecycle.onError) : ''}
                </div>
            </div>
        `;
    }

    /**
     * Render single lifecycle event
     */
    function renderLifecycleEvent(name, event) {
        return `
            <div class="lifecycle-item">
                <div class="lifecycle-header">
                    <span class="lifecycle-name">${name}</span>
                </div>
                ${event.description ? `<p class="lifecycle-description">${escapeHtml(event.description)}</p>` : ''}
                ${event.schema ? `
                    <div class="lifecycle-schema">
                        <h5 class="schema-title">Event Data</h5>
                        <pre class="code-block"><code>${JSON.stringify(event.schema, null, 2)}</code></pre>
                    </div>
                ` : ''}
            </div>
        `;
    }

    /**
     * Render security requirements
     */
    function renderWSSecurity(endpoint) {
        if (!endpoint.security || endpoint.security.length === 0) return '';

        return `
            <div class="ws-section">
                <h3 class="section-title">Security</h3>
                <div class="security-list">
                    ${endpoint.security.map(sec => {
                        const schemes = Object.keys(sec);
                        return schemes.map(scheme => `
                            <div class="security-item">
                                <code class="security-scheme">${escapeHtml(scheme)}</code>
                                ${sec[scheme].length > 0 ? `
                                    <span class="security-scopes">Scopes: ${sec[scheme].join(', ')}</span>
                                ` : ''}
                            </div>
                        `).join('');
                    }).join('')}
                </div>
            </div>
        `;
    }

    /**
     * Escape HTML
     */
    function escapeHtml(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // Export
    window.WebSocketDocs = {
        init,
        renderEndpoint,
        openPlayground
    };
})();
