# Socketeer Static Assets

This directory contains the static assets for the Socketeer documentation interface.

## Directory Structure

```
static/
├── css/
│   └── styles.css       # Main stylesheet with theme support
└── js/
    ├── app.js           # Main application logic
    ├── navigation.js    # Navigation and sidebar functionality
    ├── rest-docs.js     # REST API documentation rendering
    ├── rest-playground.js # REST API playground functionality
    ├── search.js        # Search functionality
    ├── theme.js         # Theme management system
    ├── websocket-docs.js # WebSocket documentation rendering
    └── websocket-playground.js # WebSocket playground functionality
```

## Theme System

The Socketeer documentation interface includes a comprehensive theme system with support for light and dark modes.

### Features

- **Light Theme**: Clean, bright interface optimized for daylight viewing
- **Dark Theme**: Easy-on-the-eyes dark interface for low-light environments
- **Auto Mode**: Automatically follows system theme preference
- **Smooth Transitions**: Animated theme switching for a polished experience
- **Persistent Preferences**: Theme choice is saved in browser localStorage
- **System Theme Detection**: Automatically detects and responds to OS theme changes
- **Accessibility**: WCAG AA compliant contrast ratios for both themes

### Usage

#### Theme Toggle Button

The theme toggle button is located in the top-right corner of the interface. Click it to cycle through theme preferences:

1. **Auto** (🌙/☀️) - Follows system preference
2. **Light** (🌙) - Always use light theme
3. **Dark** (☀️) - Always use dark theme

#### Programmatic Access

The theme system can be controlled programmatically via the `ThemeManager` API:

```javascript
// Toggle theme
ThemeManager.toggle();

// Set specific preference
ThemeManager.setPreference('dark');  // 'auto', 'light', or 'dark'

// Get current preference
const preference = ThemeManager.getPreference(); // Returns 'auto', 'light', or 'dark'

// Get currently applied theme
const theme = ThemeManager.getCurrent(); // Returns 'light' or 'dark'

// Get system theme
const systemTheme = ThemeManager.getSystem(); // Returns 'light' or 'dark'
```

#### Theme Change Events

Listen for theme changes in your code:

```javascript
window.addEventListener('themechange', function(event) {
    console.log('Theme changed to:', event.detail.theme);
});
```

### CSS Variables

Both themes use CSS custom properties (variables) for consistent styling:

#### Light Theme Variables
```css
--color-bg: #f8fafc;           /* Background color */
--color-fg: #1e293b;           /* Foreground/text color */
--color-card: #ffffff;         /* Card background */
--color-border: #e2e8f0;       /* Border color */
--color-primary: #2563eb;      /* Primary accent color */
--color-secondary: #64748b;    /* Secondary text color */
--color-accent: #059669;       /* Success/accent color */
--color-warning: #d97706;      /* Warning color */
--color-error: #dc2626;        /* Error color */
```

#### Dark Theme Variables
```css
--color-bg: #0f172a;           /* Background color */
--color-fg: #f1f5f9;           /* Foreground/text color */
--color-card: #1e293b;         /* Card background */
--color-border: #334155;       /* Border color */
--color-primary: #60a5fa;      /* Primary accent color */
--color-secondary: #94a3b8;    /* Secondary text color */
--color-accent: #34d399;       /* Success/accent color */
--color-warning: #fbbf24;      /* Warning color */
--color-error: #f87171;        /* Error color */
```

### Customization

To customize the theme colors, modify the CSS variables in `styles.css`:

```css
:root {
    /* Override light theme colors */
    --color-primary: #your-color;
}

[data-theme="dark"] {
    /* Override dark theme colors */
    --color-primary: #your-color;
}
```

### Browser Support

The theme system works in all modern browsers that support:
- CSS Custom Properties (CSS Variables)
- localStorage API
- matchMedia API (for system theme detection)

Fallback: If CSS variables are not supported, the interface defaults to the light theme.

## Development

### Adding New Components

When creating new UI components, always use CSS variables for colors:

```css
.my-component {
    background: var(--color-card);
    color: var(--color-fg);
    border: 1px solid var(--color-border);
}
```

This ensures your component automatically adapts to theme changes.

### Testing Themes

1. Open the documentation interface
2. Click the theme toggle button in the top-right corner
3. Verify all components render correctly in both themes
4. Check that transitions are smooth
5. Verify theme preference persists after page reload

### Accessibility Guidelines

When adding new colors or components:

- Ensure text has sufficient contrast (WCAG AA: 4.5:1 for normal text, 3:1 for large text)
- Test with browser developer tools' accessibility features
- Verify keyboard navigation works properly
- Ensure focus indicators are visible in both themes

## Performance

The theme system is optimized for performance:

- Theme preference is loaded synchronously to prevent flash of unstyled content
- CSS transitions are only applied during theme changes
- System theme detection uses efficient matchMedia API
- localStorage is used for instant theme restoration on page load
