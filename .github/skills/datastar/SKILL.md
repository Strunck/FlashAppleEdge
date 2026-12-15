---
name: datastar
description: Guide for building interactive web UIs with Datastar. Use this skill when adding frontend interactivity to Go web applications with Datastar attributes.

---

# Datastar

## Overview

Datastar is a lightweight frontend framework that enables backend-driven, interactive UIs through a hypermedia-first approach. It combines backend reactivity (similar to htmx) with frontend reactivity (like Alpine.js) using standard HTML `data-*` attributes.

## When to Use This Skill

Use this skill when:
- Adding frontend interactivity to server-rendered HTML
- Building reactive UIs driven by backend state
- Using Datastar with templ in Go applications
- Working with Server-Sent Events (SSE) for real-time updates

**Prerequisite:** When using Datastar with Go, also use the **templ** skill for HTML component patterns.

## Installation

### Browser (CDN)

```html
<script type="module" src="https://cdn.jsdelivr.net/gh/starfederation/datastar@v1.0.0-5/bundles/datastar.js"></script>
```

### Go (templ)

```
go install github.com/a-h/templ/cmd/templ@latest
```

---

# Part 1: Datastar Fundamentals

## Core Concepts

### Signals

Signals are reactive state containers. When a signal's value changes, all dependent expressions automatically update.

```html
<div data-signals="{count: 0}">
    <span data-text="$count"></span>
    <button data-on:click="$count++">Increment</button>
</div>
```

- Signal names are prefixed with `$` in expressions
- Setting a signal to `null` or `undefined` removes it
- Use dot-notation for nested signals: `$user.name`

### DOM Patching

Datastar uses morphing to update only changed DOM parts while preserving state. The backend sends HTML fragments that patch into the existing page.

## Attributes Reference

### State Management

**data-signals** - Initialize reactive signals:
```html
<div data-signals="{name: 'World', count: 0}"></div>
```

**data-computed** - Create derived read-only signals:
```html
<div data-computed="{doubled: $count * 2}"></div>
```

**data-init** - Run expressions when element loads:
```html
<div data-init="console.log('Loaded')"></div>
```

### Data Binding

**data-text** - Bind text content to an expression:
```html
<span data-text="'Hello, ' + $name"></span>
```

**data-bind** - Two-way binding for form elements:
```html
<input data-bind="$name" type="text">
```

**data-show** - Conditionally show/hide elements:
```html
<div data-show="$isVisible">Only shown when true</div>
```

### Styling

**data-class** - Conditionally apply CSS classes:
```html
<div data-class="{'active': $isActive, 'error': $hasError}"></div>
```

**data-style** - Set inline styles dynamically:
```html
<div data-style="{'color': $textColor, 'opacity': $opacity}"></div>
```

**data-attr** - Set HTML attributes dynamically:
```html
<button data-attr="{'disabled': $isLoading}">Submit</button>
```

### Events

**data-on** - Attach event listeners:
```html
<button data-on:click="$count++">Click me</button>
<input data-on:input="$search = evt.target.value">
<form data-on:submit__prevent="@post('/submit')">
```

The `evt` variable references the event object.

**data-on-intersect** - Trigger when element enters viewport:
```html
<div data-on-intersect="@get('/load-more')">Loading...</div>
```

**data-on-interval** - Run at regular intervals:
```html
<div data-on-interval="$elapsed++">Timer: <span data-text="$elapsed"></span></div>
```

**data-on-signal-patch** - Execute when signals update:
```html
<div data-on-signal-patch="console.log('Signals changed:', patch)"></div>
```

### DOM Control

**data-ref** - Create signal referencing DOM element:
```html
<input data-ref="$inputEl" type="text">
```

**data-ignore** - Exclude element from Datastar processing:
```html
<div data-ignore>Third-party widget here</div>
```

**data-ignore-morph** - Keep Datastar active but skip morphing:
```html
<div data-ignore-morph>Preserve this DOM structure</div>
```

**data-preserve-attr** - Preserve attributes during morphing:
```html
<input data-preserve-attr="value" type="text">
```

### Backend Actions

**@get(), @post(), @put(), @patch(), @delete()** - Send requests to backend:
```html
<button data-on:click="@get('/api/data')">Load</button>
<button data-on:click="@post('/api/submit')">Submit</button>
```

## Modifiers

Modifiers extend attribute behavior using double-underscore syntax:

### Timing Modifiers
- `__debounce` / `__debounce_500ms` - Debounce execution
- `__throttle` / `__throttle_1s` - Throttle execution
- `__delay` / `__delay_200ms` - Delay execution

### Event Modifiers
- `__prevent` - Call `preventDefault()`
- `__stop` - Call `stopPropagation()`
- `__capture` - Use capture phase
- `__passive` - Mark as passive listener
- `__once` - Execute only once
- `__self` - Only trigger if target is the element itself
- `__outside` - Trigger when event occurs outside element
- `__window` - Attach listener to window

### Example with Modifiers
```html
<input data-on:input__debounce_300ms="@get('/search?q=' + $query)">
<button data-on:click__once="@post('/track-click')">Track</button>
<form data-on:submit__prevent="@post('/submit')">
```

## Server-Sent Events (SSE)

Datastar uses SSE for streaming responses. The backend sends events with `text/event-stream` content type.

### SSE Event Types

**datastar-patch-elements** - Patch HTML into the DOM:
```
event: datastar-patch-elements
data: elements <div id="content">Updated content</div>
```

**datastar-patch-signals** - Update signal values:
```
event: datastar-patch-signals
data: signals {count: 42}
```

**datastar-remove-elements** - Remove elements by selector:
```
event: datastar-remove-elements
data: selector #old-element
```

---



## Tips

1. **Signal naming:** Use `$` prefix in expressions, not in Go code
2. **Avoid conflicts:** Use `data.Text()` for Datastar text binding, gomponents `Text()` for static content
3. **Modifiers:** Chain multiple modifiers: `data.On("click", "...", data.ModifierPrevent, data.ModifierOnce)`
4. **SSE IDs:** Elements patched via SSE need matching `id` attributes
5. **Morphing:** Datastar preserves form input state during DOM updates by default