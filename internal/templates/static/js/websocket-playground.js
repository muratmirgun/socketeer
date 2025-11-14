/**
 * WebSocket Playground Module
 * Handles WebSocket connection testing and message interaction
 */

(function() {
    'use strict';

    let apiSpec = null;
    let activeConnections = new Map(); // connectionId -> connection object
    let currentConnectionId = null;

    /**
     * Initialize WebSocket Playground
     */
    function init(spec) {
        apiSpec = spec;
    }

    /**
     * Render WebSocket playground for an endpoint
     */
    function renderPlayground(endpointId) {
        const wsEndpoint = findWSEndpoint(endpointId);
        if (!wsEndpoint) {
            return '<div class="error">WebSocket endpoint not found</div>';
        }

        return `
            <div class="playground-container ws-playground-container">
                ${renderPlaygroundHeader(wsEndpoint)}
                ${renderConnectionPanel(wsEndpoint)}
                ${renderMessagePanel(wsEndpoint)}
                ${renderStreamPanel()}
                ${renderConnectionsPanel()}
            </div>
        `;
    }

    /**
     * Render playground header
     */
    function renderPlaygroundHeader(endpoint) {
        return `
            <div class="playground-header">
                <div class="playground-title-row">
                    <span class="ws-badge">WebSocket</span>
                    <span class="ws-path">${escapeHtml(endpoint.path || endpoint.endpoint || '')}</span>
                    <button class="btn-back" onclick="window.ContentManager.showEndpoint('${endpoint.id}')">
                        ← Back to Documentation
                    </button>
                </div>
                <h2 class="playground-summary">${escapeHtml(endpoint.name || endpoint.group || 'WebSocket Playground')}</h2>
                ${endpoint.description ? `<p class="description">${escapeHtml(endpoint.description)}</p>` : ''}
            </div>
        `;
    }

    /**
     * Render connection panel
     */
    function renderConnectionPanel(endpoint) {
        const connectionParams = endpoint.connectionParams || [];
        const protocols = endpoint.subprotocols || endpoint.protocols || [];

        return `
            <div class="playground-section ws-connection-section">
                <div class="section-header-row">
                    <h3 class="section-title">Connection</h3>
                    <div class="connection-status" id="connection-status">
                        <span class="status-indicator status-disconnected"></span>
                        <span class="status-text">Disconnected</span>
                    </div>
                </div>

                <form id="ws-connection-form" onsubmit="window.WSPlayground.handleConnect(event, '${endpoint.id}')">
                    <!-- WebSocket URL -->
                    <div class="form-group">
                        <label class="form-label">WebSocket URL</label>
                        <div class="url-input-group">
                            <input 
                                type="text" 
                                id="ws-url" 
                                class="form-input url-path-input" 
                                value="${getDefaultWSURL(endpoint)}"
                                placeholder="ws://localhost:8080/ws/chat"
                                required
                            />
                        </div>
                        <div class="form-hint">Enter the full WebSocket URL (ws:// or wss://)</div>
                    </div>

                    ${protocols.length > 0 ? renderProtocolsField(protocols) : ''}
                    ${connectionParams.length > 0 ? renderConnectionParams(connectionParams) : ''}
                    ${renderConnectionHeaders()}

                    <!-- Connection Actions -->
                    <div class="form-actions">
                        <button type="submit" class="btn-primary btn-connect" id="btn-connect">
                            Connect
                        </button>
                        <button type="button" class="btn-secondary btn-disconnect" id="btn-disconnect" style="display: none;" onclick="window.WSPlayground.handleDisconnect()">
                            Disconnect
                        </button>
                    </div>
                </form>
            </div>
        `;
    }

    /**
     * Render protocols field
     */
    function renderProtocolsField(protocols) {
        return `
            <div class="form-group">
                <label class="form-label">Subprotocol (Optional)</label>
                <select id="ws-protocol" class="form-select">
                    <option value="">None</option>
                    ${protocols.map(p => `<option value="${escapeHtml(p)}">${escapeHtml(p)}</option>`).join('')}
                </select>
                <div class="form-hint">Select a WebSocket subprotocol if required</div>
            </div>
        `;
    }

    /**
     * Render connection parameters
     */
    function renderConnectionParams(params) {
        return `
            <div class="form-group">
                <label class="form-label">Connection Parameters</label>
                <div class="param-list-form">
                    ${params.map((param, index) => `
                        <div class="param-input-row">
                            <div class="param-input-header">
                                <span class="param-label">
                                    ${escapeHtml(param.name)}
                                    ${param.required ? '<span class="badge-required">Required</span>' : '<span class="badge-optional">Optional</span>'}
                                </span>
                                <span class="param-type-hint">${escapeHtml(param.type || 'string')}</span>
                            </div>
                            ${param.description ? `<div class="param-hint">${escapeHtml(param.description)}</div>` : ''}
                            <input 
                                type="text" 
                                class="form-input" 
                                id="conn-param-${index}"
                                data-param-name="${escapeHtml(param.name)}"
                                data-param-in="${escapeHtml(param.in || 'query')}"
                                placeholder="${param.example || ''}"
                                ${param.required ? 'required' : ''}
                            />
                        </div>
                    `).join('')}
                </div>
            </div>
        `;
    }

    /**
     * Render connection headers
     */
    function renderConnectionHeaders() {
        return `
            <div class="form-group">
                <label class="form-label">Headers (Optional)</label>
                <div id="ws-headers-container">
                    <div class="header-row">
                        <input type="text" class="form-input header-name" placeholder="Header name" />
                        <input type="text" class="form-input header-value" placeholder="Header value" />
                        <button type="button" class="btn-icon btn-remove-header" onclick="this.parentElement.remove()" style="display: none;">✕</button>
                    </div>
                </div>
                <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.addHeaderRow()">+ Add Header</button>
            </div>
        `;
    }

    /**
     * Render message sending panel
     */
    function renderMessagePanel(endpoint) {
        const messages = endpoint.messages || [];
        const sendMessages = messages.filter(m => 
            m.direction === 'send' || m.direction === 'client-to-server' || m.direction === 'bidirectional'
        );

        return `
            <div class="playground-section ws-message-section" id="ws-message-section" style="display: none;">
                <h3 class="section-title">Send Message</h3>

                <form id="ws-message-form" onsubmit="window.WSPlayground.handleSendMessage(event)">
                    ${sendMessages.length > 0 ? renderMessageTypeSelector(sendMessages) : ''}
                    
                    <!-- Message Payload -->
                    <div class="form-group">
                        <label class="form-label">Message Payload</label>
                        <div class="body-editor-header">
                            <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.formatMessageJSON()">Format JSON</button>
                            <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.clearMessage()">Clear</button>
                        </div>
                        <textarea 
                            id="ws-message-payload" 
                            class="form-textarea body-editor" 
                            rows="10"
                            placeholder='{"type": "message", "data": "Hello"}'
                        ></textarea>
                        <div class="form-hint" id="message-validation-hint"></div>
                    </div>

                    <!-- Send Actions -->
                    <div class="form-actions">
                        <button type="submit" class="btn-primary btn-send">
                            Send Message
                        </button>
                        <button type="button" class="btn-secondary" onclick="window.WSPlayground.validateMessage()">
                            Validate
                        </button>
                    </div>
                </form>
            </div>
        `;
    }

    /**
     * Render message type selector
     */
    function renderMessageTypeSelector(messages) {
        return `
            <div class="form-group">
                <label class="form-label">Message Type</label>
                <select id="ws-message-type" class="form-select" onchange="window.WSPlayground.handleMessageTypeChange()">
                    <option value="">Custom Message</option>
                    ${messages.map(msg => `
                        <option value="${escapeHtml(msg.type)}" data-schema='${JSON.stringify(msg.schema || {})}'>${escapeHtml(msg.type)}</option>
                    `).join('')}
                </select>
                <div class="form-hint" id="message-type-hint"></div>
            </div>
        `;
    }

    /**
     * Render message stream panel
     */
    function renderStreamPanel() {
        return `
            <div class="playground-section ws-stream-section" id="ws-stream-section" style="display: none;">
                <div class="section-header-row">
                    <h3 class="section-title">Message Stream</h3>
                    <div class="stream-controls">
                        <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.filterMessages('all')">All</button>
                        <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.filterMessages('sent')">Sent</button>
                        <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.filterMessages('received')">Received</button>
                        <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.filterMessages('lifecycle')">Events</button>
                        <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.clearStream()">Clear</button>
                    </div>
                </div>

                <div class="message-stream" id="message-stream">
                    <div class="stream-empty">No messages yet. Connect and send a message to get started.</div>
                </div>
            </div>
        `;
    }

    /**
     * Render connections panel (for multi-connection support)
     */
    function renderConnectionsPanel() {
        return `
            <div class="playground-section ws-connections-section" id="ws-connections-section" style="display: none;">
                <div class="section-header-row">
                    <h3 class="section-title">Active Connections</h3>
                    <span class="connection-count" id="connection-count">0 connections</span>
                </div>

                <div class="connections-list" id="connections-list">
                    <div class="connections-empty">No active connections</div>
                </div>
            </div>
        `;
    }

    /**
     * Get default WebSocket URL for endpoint
     */
    function getDefaultWSURL(endpoint) {
        const path = endpoint.path || endpoint.endpoint || '/ws';
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const host = window.location.host;
        return `${protocol}//${host}${path}`;
    }

    /**
     * Find WebSocket endpoint by ID
     */
    function findWSEndpoint(endpointId) {
        if (!apiSpec || !apiSpec.websockets) return null;

        const id = endpointId.replace('ws-', '');
        
        for (const endpoint of apiSpec.websockets) {
            const endpointPath = (endpoint.path || endpoint.endpoint || '').replace(/^\//, '');
            if (endpointPath === id || endpoint.id === endpointId) {
                return { ...endpoint, id: endpointId };
            }
        }

        return null;
    }

    /**
     * Escape HTML
     */
    function escapeHtml(str) {
        if (!str) return '';
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    // Export public API
    window.WSPlayground = {
        init,
        renderPlayground,
        handleConnect: null,  // Will be set below
        handleDisconnect: null,
        handleSendMessage: null,
        handleMessageTypeChange: null,
        addHeaderRow: null,
        formatMessageJSON: null,
        clearMessage: null,
        validateMessage: null,
        filterMessages: null,
        clearStream: null
    };

})();

/**
 * Connection Management
 */

/**
 * Handle connect button click
 */
function handleConnect(event, endpointId) {
    event.preventDefault();

    const url = document.getElementById('ws-url').value.trim();
    if (!url) {
        showError('WebSocket URL is required');
        return;
    }

    // Build target URL with parameters
    const targetURL = buildTargetURL(url);
    
    // Get headers
    const headers = getConnectionHeaders();
    
    // Get protocols
    const protocolSelect = document.getElementById('ws-protocol');
    const protocols = protocolSelect && protocolSelect.value ? [protocolSelect.value] : [];

    // Build proxy URL
    const proxyURL = buildProxyURL(targetURL, headers, protocols);

    // Update UI
    updateConnectionStatus('connecting', 'Connecting...');
    disableConnectionForm();

    // Create WebSocket connection
    try {
        const ws = new WebSocket(proxyURL);
        const connectionId = generateConnectionId();

        // Store connection
        const connection = {
            id: connectionId,
            ws: ws,
            targetURL: targetURL,
            connectedAt: new Date(),
            messages: [],
            stats: {
                sent: 0,
                received: 0,
                bytesSent: 0,
                bytesReceived: 0
            }
        };

        activeConnections.set(connectionId, connection);
        currentConnectionId = connectionId;

        // Set up event handlers
        setupWebSocketHandlers(ws, connection);

    } catch (error) {
        console.error('Failed to create WebSocket:', error);
        showError('Failed to create WebSocket connection: ' + error.message);
        updateConnectionStatus('disconnected', 'Disconnected');
        enableConnectionForm();
    }
}

/**
 * Handle disconnect button click
 */
function handleDisconnect() {
    if (!currentConnectionId) return;

    const connection = activeConnections.get(currentConnectionId);
    if (connection && connection.ws) {
        connection.ws.close(1000, 'User disconnected');
    }
}

/**
 * Build target URL with connection parameters
 */
function buildTargetURL(baseURL) {
    const params = [];
    
    // Get connection parameters
    const paramInputs = document.querySelectorAll('[data-param-name]');
    paramInputs.forEach(input => {
        const name = input.dataset.paramName;
        const value = input.value.trim();
        const paramIn = input.dataset.paramIn || 'query';
        
        if (value) {
            if (paramIn === 'query') {
                params.push(`${encodeURIComponent(name)}=${encodeURIComponent(value)}`);
            } else if (paramIn === 'path') {
                // Replace path parameter
                baseURL = baseURL.replace(`{${name}}`, encodeURIComponent(value));
            }
        }
    });

    // Append query parameters
    if (params.length > 0) {
        const separator = baseURL.includes('?') ? '&' : '?';
        return baseURL + separator + params.join('&');
    }

    return baseURL;
}

/**
 * Get connection headers
 */
function getConnectionHeaders() {
    const headers = {};
    const headerRows = document.querySelectorAll('#ws-headers-container .header-row');
    
    headerRows.forEach(row => {
        const nameInput = row.querySelector('.header-name');
        const valueInput = row.querySelector('.header-value');
        
        if (nameInput && valueInput) {
            const name = nameInput.value.trim();
            const value = valueInput.value.trim();
            
            if (name && value) {
                headers[name] = value;
            }
        }
    });

    return headers;
}

/**
 * Build proxy URL for WebSocket connection
 */
function buildProxyURL(targetURL, headers, protocols) {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    let proxyURL = `${protocol}//${host}/api/playground/ws?target=${encodeURIComponent(targetURL)}`;

    if (Object.keys(headers).length > 0) {
        proxyURL += `&headers=${encodeURIComponent(JSON.stringify(headers))}`;
    }

    if (protocols.length > 0) {
        proxyURL += `&protocols=${encodeURIComponent(JSON.stringify(protocols))}`;
    }

    return proxyURL;
}

/**
 * Set up WebSocket event handlers
 */
function setupWebSocketHandlers(ws, connection) {
    ws.onopen = function(event) {
        console.log('WebSocket connected:', event);
        updateConnectionStatus('connected', 'Connected');
        showMessagePanel();
        showStreamPanel();
        showConnectionsPanel();
        updateConnectionsList();
    };

    ws.onmessage = function(event) {
        console.log('WebSocket message:', event.data);
        handleWebSocketMessage(connection, event.data);
    };

    ws.onerror = function(event) {
        console.error('WebSocket error:', event);
        addLifecycleEvent(connection, 'error', 'Connection error occurred');
    };

    ws.onclose = function(event) {
        console.log('WebSocket closed:', event);
        updateConnectionStatus('disconnected', 'Disconnected');
        enableConnectionForm();
        
        // Add disconnect event
        addLifecycleEvent(connection, 'disconnected', `Connection closed (code: ${event.code})`);
        
        // Remove from active connections
        activeConnections.delete(connection.id);
        if (currentConnectionId === connection.id) {
            currentConnectionId = null;
        }
        updateConnectionsList();
    };
}

/**
 * Update connection status display
 */
function updateConnectionStatus(status, text) {
    const statusElement = document.getElementById('connection-status');
    if (!statusElement) return;

    const indicator = statusElement.querySelector('.status-indicator');
    const statusText = statusElement.querySelector('.status-text');

    if (indicator) {
        indicator.className = 'status-indicator status-' + status;
    }

    if (statusText) {
        statusText.textContent = text;
    }
}

/**
 * Disable connection form
 */
function disableConnectionForm() {
    const form = document.getElementById('ws-connection-form');
    if (!form) return;

    const inputs = form.querySelectorAll('input, select, textarea');
    inputs.forEach(input => input.disabled = true);

    const connectBtn = document.getElementById('btn-connect');
    const disconnectBtn = document.getElementById('btn-disconnect');

    if (connectBtn) {
        connectBtn.style.display = 'none';
    }
    if (disconnectBtn) {
        disconnectBtn.style.display = 'inline-block';
    }
}

/**
 * Enable connection form
 */
function enableConnectionForm() {
    const form = document.getElementById('ws-connection-form');
    if (!form) return;

    const inputs = form.querySelectorAll('input, select, textarea');
    inputs.forEach(input => input.disabled = false);

    const connectBtn = document.getElementById('btn-connect');
    const disconnectBtn = document.getElementById('btn-disconnect');

    if (connectBtn) {
        connectBtn.style.display = 'inline-block';
    }
    if (disconnectBtn) {
        disconnectBtn.style.display = 'none';
    }
}

/**
 * Show message panel
 */
function showMessagePanel() {
    const panel = document.getElementById('ws-message-section');
    if (panel) {
        panel.style.display = 'block';
    }
}

/**
 * Show stream panel
 */
function showStreamPanel() {
    const panel = document.getElementById('ws-stream-section');
    if (panel) {
        panel.style.display = 'block';
    }
}

/**
 * Show connections panel
 */
function showConnectionsPanel() {
    const panel = document.getElementById('ws-connections-section');
    if (panel) {
        panel.style.display = 'block';
    }
}

/**
 * Generate unique connection ID
 */
function generateConnectionId() {
    return 'conn-' + Date.now() + '-' + Math.random().toString(36).substr(2, 9);
}

/**
 * Add header row
 */
function addHeaderRow() {
    const container = document.getElementById('ws-headers-container');
    if (!container) return;

    const row = document.createElement('div');
    row.className = 'header-row';
    row.innerHTML = `
        <input type="text" class="form-input header-name" placeholder="Header name" />
        <input type="text" class="form-input header-value" placeholder="Header value" />
        <button type="button" class="btn-icon btn-remove-header" onclick="this.parentElement.remove()">✕</button>
    `;

    container.appendChild(row);
}

/**
 * Show error message
 */
function showError(message) {
    const hint = document.getElementById('message-validation-hint');
    if (hint) {
        hint.textContent = message;
        hint.className = 'form-hint validation-error';
    } else {
        alert(message);
    }
}

// Update exports
window.WSPlayground.handleConnect = handleConnect;
window.WSPlayground.handleDisconnect = handleDisconnect;
window.WSPlayground.addHeaderRow = addHeaderRow;

/**
 * Message Sending
 */

/**
 * Handle send message form submission
 */
function handleSendMessage(event) {
    event.preventDefault();

    if (!currentConnectionId) {
        showError('No active connection');
        return;
    }

    const connection = activeConnections.get(currentConnectionId);
    if (!connection || !connection.ws || connection.ws.readyState !== WebSocket.OPEN) {
        showError('Connection is not open');
        return;
    }

    const payload = document.getElementById('ws-message-payload').value.trim();
    if (!payload) {
        showError('Message payload is required');
        return;
    }

    // Validate JSON
    try {
        JSON.parse(payload);
    } catch (error) {
        showError('Invalid JSON: ' + error.message);
        return;
    }

    // Send message
    try {
        connection.ws.send(payload);
        
        // Add to message stream
        addMessageToStream(connection, {
            direction: 'sent',
            type: 'text',
            data: JSON.parse(payload),
            rawData: payload,
            timestamp: new Date(),
            size: payload.length
        });

        // Update stats
        connection.stats.sent++;
        connection.stats.bytesSent += payload.length;
        updateConnectionsList();

        // Clear validation hint
        const hint = document.getElementById('message-validation-hint');
        if (hint) {
            hint.textContent = 'Message sent successfully';
            hint.className = 'form-hint validation-success';
            setTimeout(() => {
                hint.textContent = '';
                hint.className = 'form-hint';
            }, 3000);
        }

    } catch (error) {
        console.error('Failed to send message:', error);
        showError('Failed to send message: ' + error.message);
    }
}

/**
 * Handle message type change
 */
function handleMessageTypeChange() {
    const select = document.getElementById('ws-message-type');
    if (!select) return;

    const selectedOption = select.options[select.selectedIndex];
    const schema = selectedOption.dataset.schema;
    const hint = document.getElementById('message-type-hint');
    const payload = document.getElementById('ws-message-payload');

    if (schema && schema !== '{}') {
        try {
            const schemaObj = JSON.parse(schema);
            
            // Generate example payload from schema
            const example = generateExampleFromSchema(schemaObj);
            if (payload) {
                payload.value = JSON.stringify(example, null, 2);
            }

            // Show hint
            if (hint) {
                hint.textContent = 'Example payload generated from schema';
                hint.className = 'form-hint validation-info';
            }
        } catch (error) {
            console.error('Failed to parse schema:', error);
        }
    } else {
        if (hint) {
            hint.textContent = '';
        }
    }
}

/**
 * Generate example payload from JSON schema
 */
function generateExampleFromSchema(schema) {
    if (!schema || typeof schema !== 'object') {
        return {};
    }

    // If schema has an example, use it
    if (schema.example !== undefined) {
        return schema.example;
    }

    // Generate based on type
    if (schema.type === 'object' && schema.properties) {
        const example = {};
        for (const [key, prop] of Object.entries(schema.properties)) {
            example[key] = generateExampleFromSchema(prop);
        }
        return example;
    }

    if (schema.type === 'array' && schema.items) {
        return [generateExampleFromSchema(schema.items)];
    }

    if (schema.type === 'string') {
        return schema.enum ? schema.enum[0] : 'example';
    }

    if (schema.type === 'number' || schema.type === 'integer') {
        return schema.minimum !== undefined ? schema.minimum : 0;
    }

    if (schema.type === 'boolean') {
        return false;
    }

    return null;
}

/**
 * Format message JSON
 */
function formatMessageJSON() {
    const payload = document.getElementById('ws-message-payload');
    if (!payload) return;

    const text = payload.value.trim();
    if (!text) return;

    try {
        const parsed = JSON.parse(text);
        payload.value = JSON.stringify(parsed, null, 2);
        
        const hint = document.getElementById('message-validation-hint');
        if (hint) {
            hint.textContent = 'JSON formatted successfully';
            hint.className = 'form-hint validation-success';
            setTimeout(() => {
                hint.textContent = '';
                hint.className = 'form-hint';
            }, 2000);
        }
    } catch (error) {
        showError('Invalid JSON: ' + error.message);
    }
}

/**
 * Clear message payload
 */
function clearMessage() {
    const payload = document.getElementById('ws-message-payload');
    if (payload) {
        payload.value = '';
    }

    const hint = document.getElementById('message-validation-hint');
    if (hint) {
        hint.textContent = '';
        hint.className = 'form-hint';
    }
}

/**
 * Validate message without sending
 */
function validateMessage() {
    const payload = document.getElementById('ws-message-payload');
    if (!payload) return;

    const text = payload.value.trim();
    if (!text) {
        showError('Message payload is required');
        return;
    }

    try {
        const parsed = JSON.parse(text);
        
        const hint = document.getElementById('message-validation-hint');
        if (hint) {
            hint.textContent = '✓ Valid JSON message';
            hint.className = 'form-hint validation-success';
        }

        // Additional schema validation could go here
        console.log('Message validated:', parsed);

    } catch (error) {
        showError('Invalid JSON: ' + error.message);
    }
}

// Update exports
window.WSPlayground.handleSendMessage = handleSendMessage;
window.WSPlayground.handleMessageTypeChange = handleMessageTypeChange;
window.WSPlayground.formatMessageJSON = formatMessageJSON;
window.WSPlayground.clearMessage = clearMessage;
window.WSPlayground.validateMessage = validateMessage;

/**
 * Message Stream Display
 */

let currentFilter = 'all'; // all, sent, received, lifecycle

/**
 * Handle WebSocket message received
 */
function handleWebSocketMessage(connection, data) {
    try {
        // Try to parse as JSON
        const parsed = JSON.parse(data);
        
        // Check if it's a lifecycle event from the proxy
        if (parsed.type === 'lifecycle') {
            addLifecycleEvent(connection, parsed.event, parsed.error || parsed.reason || 'Event occurred', parsed);
            return;
        }

        // Regular message
        addMessageToStream(connection, {
            direction: 'received',
            type: 'text',
            data: parsed,
            rawData: data,
            timestamp: new Date(),
            size: data.length
        });

        // Update stats
        connection.stats.received++;
        connection.stats.bytesReceived += data.length;
        updateConnectionsList();

    } catch (error) {
        // Not JSON, treat as plain text
        addMessageToStream(connection, {
            direction: 'received',
            type: 'text',
            data: data,
            rawData: data,
            timestamp: new Date(),
            size: data.length
        });

        connection.stats.received++;
        connection.stats.bytesReceived += data.length;
        updateConnectionsList();
    }
}

/**
 * Add message to stream display
 */
function addMessageToStream(connection, message) {
    // Store in connection
    connection.messages.push(message);

    // Only display if this is the current connection
    if (connection.id !== currentConnectionId) {
        return;
    }

    // Check filter
    if (!shouldDisplayMessage(message)) {
        return;
    }

    const stream = document.getElementById('message-stream');
    if (!stream) return;

    // Remove empty state
    const empty = stream.querySelector('.stream-empty');
    if (empty) {
        empty.remove();
    }

    // Create message element
    const messageEl = createMessageElement(message);
    stream.appendChild(messageEl);

    // Auto-scroll to bottom
    stream.scrollTop = stream.scrollHeight;

    // Limit messages in DOM (keep last 100)
    const messages = stream.querySelectorAll('.stream-message');
    if (messages.length > 100) {
        messages[0].remove();
    }
}

/**
 * Create message element for display
 */
function createMessageElement(message) {
    const div = document.createElement('div');
    div.className = `stream-message stream-message-${message.direction}`;
    div.dataset.messageType = message.direction;

    const timestamp = formatTimestamp(message.timestamp);
    const directionIcon = message.direction === 'sent' ? '↑' : '↓';
    const directionLabel = message.direction === 'sent' ? 'Sent' : 'Received';
    const directionClass = message.direction === 'sent' ? 'direction-send' : 'direction-receive';

    // Format message data
    let formattedData;
    if (typeof message.data === 'object') {
        formattedData = JSON.stringify(message.data, null, 2);
    } else {
        formattedData = String(message.data);
    }

    div.innerHTML = `
        <div class="stream-message-header">
            <span class="direction-indicator ${directionClass}">${directionIcon}</span>
            <span class="stream-message-direction">${directionLabel}</span>
            <span class="stream-message-timestamp">${timestamp}</span>
            <span class="stream-message-size">${formatBytes(message.size)}</span>
        </div>
        <div class="stream-message-body">
            <pre><code>${escapeHtml(formattedData)}</code></pre>
        </div>
    `;

    return div;
}

/**
 * Add lifecycle event to stream
 */
function addLifecycleEvent(connection, event, message, data) {
    const lifecycleMessage = {
        direction: 'lifecycle',
        type: 'lifecycle',
        event: event,
        data: { event, message, ...data },
        rawData: JSON.stringify({ event, message }),
        timestamp: new Date(),
        size: 0
    };

    // Store in connection
    connection.messages.push(lifecycleMessage);

    // Only display if this is the current connection
    if (connection.id !== currentConnectionId) {
        return;
    }

    // Check filter
    if (!shouldDisplayMessage(lifecycleMessage)) {
        return;
    }

    const stream = document.getElementById('message-stream');
    if (!stream) return;

    // Remove empty state
    const empty = stream.querySelector('.stream-empty');
    if (empty) {
        empty.remove();
    }

    // Create lifecycle event element
    const div = document.createElement('div');
    div.className = 'stream-message stream-lifecycle-event';
    div.dataset.messageType = 'lifecycle';

    const timestamp = formatTimestamp(lifecycleMessage.timestamp);
    const eventIcon = getLifecycleIcon(event);

    div.innerHTML = `
        <div class="stream-message-header">
            <span class="lifecycle-icon">${eventIcon}</span>
            <span class="stream-message-direction">Event: ${escapeHtml(event)}</span>
            <span class="stream-message-timestamp">${timestamp}</span>
        </div>
        <div class="stream-message-body">
            <div class="lifecycle-message">${escapeHtml(message)}</div>
        </div>
    `;

    stream.appendChild(div);

    // Auto-scroll to bottom
    stream.scrollTop = stream.scrollHeight;
}

/**
 * Get icon for lifecycle event
 */
function getLifecycleIcon(event) {
    const icons = {
        'connected': '🟢',
        'disconnected': '🔴',
        'error': '⚠️',
        'connection_failed': '❌'
    };
    return icons[event] || '📡';
}

/**
 * Check if message should be displayed based on current filter
 */
function shouldDisplayMessage(message) {
    if (currentFilter === 'all') {
        return true;
    }
    if (currentFilter === 'sent' && message.direction === 'sent') {
        return true;
    }
    if (currentFilter === 'received' && message.direction === 'received') {
        return true;
    }
    if (currentFilter === 'lifecycle' && message.direction === 'lifecycle') {
        return true;
    }
    return false;
}

/**
 * Filter messages in stream
 */
function filterMessages(filter) {
    currentFilter = filter;

    const stream = document.getElementById('message-stream');
    if (!stream) return;

    const messages = stream.querySelectorAll('.stream-message');
    
    if (filter === 'all') {
        messages.forEach(msg => msg.style.display = 'block');
    } else {
        messages.forEach(msg => {
            const type = msg.dataset.messageType;
            if (type === filter) {
                msg.style.display = 'block';
            } else {
                msg.style.display = 'none';
            }
        });
    }

    // Update active button state
    const buttons = document.querySelectorAll('.stream-controls .btn-link');
    buttons.forEach(btn => {
        btn.classList.remove('active');
        if (btn.textContent.toLowerCase().includes(filter) || 
            (filter === 'all' && btn.textContent === 'All') ||
            (filter === 'lifecycle' && btn.textContent === 'Events')) {
            btn.classList.add('active');
        }
    });
}

/**
 * Clear message stream
 */
function clearStream() {
    const stream = document.getElementById('message-stream');
    if (!stream) return;

    stream.innerHTML = '<div class="stream-empty">Message stream cleared</div>';

    // Clear messages from current connection
    if (currentConnectionId) {
        const connection = activeConnections.get(currentConnectionId);
        if (connection) {
            connection.messages = [];
        }
    }
}

/**
 * Format timestamp
 */
function formatTimestamp(date) {
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    const seconds = String(date.getSeconds()).padStart(2, '0');
    const ms = String(date.getMilliseconds()).padStart(3, '0');
    return `${hours}:${minutes}:${seconds}.${ms}`;
}

/**
 * Format bytes
 */
function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i];
}

/**
 * Escape HTML
 */
function escapeHtml(str) {
    if (!str) return '';
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML;
}

// Update exports
window.WSPlayground.filterMessages = filterMessages;
window.WSPlayground.clearStream = clearStream;

/**
 * Multi-Connection Support
 */

/**
 * Update connections list display
 */
function updateConnectionsList() {
    const container = document.getElementById('connections-list');
    if (!container) return;

    const count = document.getElementById('connection-count');
    if (count) {
        const numConnections = activeConnections.size;
        count.textContent = `${numConnections} connection${numConnections !== 1 ? 's' : ''}`;
    }

    if (activeConnections.size === 0) {
        container.innerHTML = '<div class="connections-empty">No active connections</div>';
        return;
    }

    // Build connections list
    let html = '';
    for (const [id, connection] of activeConnections.entries()) {
        const isActive = id === currentConnectionId;
        const duration = formatDuration(Date.now() - connection.connectedAt.getTime());
        const status = connection.ws.readyState === WebSocket.OPEN ? 'connected' : 'disconnected';

        html += `
            <div class="connection-item ${isActive ? 'connection-active' : ''}" data-connection-id="${id}">
                <div class="connection-item-header">
                    <span class="status-indicator status-${status}"></span>
                    <span class="connection-id">${escapeHtml(id)}</span>
                    <button type="button" class="btn-link btn-sm" onclick="window.WSPlayground.switchConnection('${id}')">
                        ${isActive ? 'Active' : 'Switch'}
                    </button>
                    <button type="button" class="btn-icon btn-sm" onclick="window.WSPlayground.closeConnection('${id}')" title="Close connection">✕</button>
                </div>
                <div class="connection-item-body">
                    <div class="connection-url">${escapeHtml(connection.targetURL)}</div>
                    <div class="connection-stats">
                        <span class="stat-item">⏱ ${duration}</span>
                        <span class="stat-item">↑ ${connection.stats.sent} (${formatBytes(connection.stats.bytesSent)})</span>
                        <span class="stat-item">↓ ${connection.stats.received} (${formatBytes(connection.stats.bytesReceived)})</span>
                        <span class="stat-item">📊 ${connection.messages.length} messages</span>
                    </div>
                </div>
            </div>
        `;
    }

    container.innerHTML = html;
}

/**
 * Switch to a different connection
 */
function switchConnection(connectionId) {
    const connection = activeConnections.get(connectionId);
    if (!connection) {
        console.error('Connection not found:', connectionId);
        return;
    }

    currentConnectionId = connectionId;

    // Update UI
    updateConnectionsList();
    refreshMessageStream(connection);

    // Update connection status
    const status = connection.ws.readyState === WebSocket.OPEN ? 'connected' : 'disconnected';
    const statusText = status === 'connected' ? 'Connected' : 'Disconnected';
    updateConnectionStatus(status, statusText);

    // Update form state
    if (status === 'connected') {
        disableConnectionForm();
        showMessagePanel();
        showStreamPanel();
    } else {
        enableConnectionForm();
    }
}

/**
 * Close a specific connection
 */
function closeConnection(connectionId) {
    const connection = activeConnections.get(connectionId);
    if (!connection) {
        return;
    }

    // Close WebSocket
    if (connection.ws) {
        connection.ws.close(1000, 'User closed connection');
    }

    // Remove from active connections
    activeConnections.delete(connectionId);

    // If this was the current connection, switch to another or clear
    if (currentConnectionId === connectionId) {
        if (activeConnections.size > 0) {
            // Switch to first available connection
            const firstId = activeConnections.keys().next().value;
            switchConnection(firstId);
        } else {
            currentConnectionId = null;
            updateConnectionStatus('disconnected', 'Disconnected');
            enableConnectionForm();
            clearStream();
        }
    }

    updateConnectionsList();
}

/**
 * Refresh message stream for a connection
 */
function refreshMessageStream(connection) {
    const stream = document.getElementById('message-stream');
    if (!stream) return;

    // Clear current stream
    stream.innerHTML = '';

    if (connection.messages.length === 0) {
        stream.innerHTML = '<div class="stream-empty">No messages yet</div>';
        return;
    }

    // Display all messages for this connection
    connection.messages.forEach(message => {
        if (shouldDisplayMessage(message)) {
            const messageEl = message.direction === 'lifecycle' 
                ? createLifecycleElement(message)
                : createMessageElement(message);
            stream.appendChild(messageEl);
        }
    });

    // Auto-scroll to bottom
    stream.scrollTop = stream.scrollHeight;
}

/**
 * Create lifecycle event element
 */
function createLifecycleElement(message) {
    const div = document.createElement('div');
    div.className = 'stream-message stream-lifecycle-event';
    div.dataset.messageType = 'lifecycle';

    const timestamp = formatTimestamp(message.timestamp);
    const eventIcon = getLifecycleIcon(message.event);

    div.innerHTML = `
        <div class="stream-message-header">
            <span class="lifecycle-icon">${eventIcon}</span>
            <span class="stream-message-direction">Event: ${escapeHtml(message.event)}</span>
            <span class="stream-message-timestamp">${timestamp}</span>
        </div>
        <div class="stream-message-body">
            <div class="lifecycle-message">${escapeHtml(message.data.message || '')}</div>
        </div>
    `;

    return div;
}

/**
 * Format duration
 */
function formatDuration(ms) {
    const seconds = Math.floor(ms / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);

    if (hours > 0) {
        return `${hours}h ${minutes % 60}m`;
    } else if (minutes > 0) {
        return `${minutes}m ${seconds % 60}s`;
    } else {
        return `${seconds}s`;
    }
}

// Update exports
window.WSPlayground.switchConnection = switchConnection;
window.WSPlayground.closeConnection = closeConnection;
window.WSPlayground.updateConnectionsList = updateConnectionsList;
