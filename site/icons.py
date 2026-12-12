"""Small inline icons for a dependency-free browser bundle."""

PATHS = {
    "menu": "M3 6h18M3 12h18M3 18h18",
    "search": "M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0Zm-2 5.5 5 5",
    "external": "M7 17 18 6M7 6h11v11",
    "diagonal": "M6 18 18 6M7 6h11v11",
    "moon": "M21 13A9 9 0 1 1 11 3a7.25 7.25 0 0 0 10 10Z",
    "sun": "M17 12a5 5 0 1 1-10 0 5 5 0 1 1 10 0ZM12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5",
    "branch": "M6 3v12m12-6c0 6-4 9-9 9m0 0a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM21 6a3 3 0 1 1-6 0 3 3 0 1 1 6 0Z",
    "book": "M12 6C9 4 5 4 2 5v14c3-1 7-1 10 1 3-2 7-2 10-1V5c-3-1-7-1-10 1Zm0 0v14",
    "arrow": "M4 12h16m-7-7 7 7-7 7",
    "back": "M20 12H4m7-7-7 7 7 7",
    "play": "M6 4.8Q6 3 7.7 4L20 11.1q1.6.9 0 1.8L7.7 20Q6 21 6 19.2Z",
    "dashboard": "M3 4h7v9H3zM14 4h7v5h-7zM14 13h7v7h-7zM3 17h7v3H3z",
    "sliders": "M4 6h4m4 0h8M8 4h4v4H8zM4 12h10m4 0h2m-6-2h4v4h-4zM4 18h2m4 0h10m-14-2h4v4H6z",
    "shield": "M12 2c2 2 5.5 3.3 8 3.6V12c0 5-4 8.3-8 10-4-1.7-8-5-8-10V5.6C6.5 5.3 10 4 12 2Zm-3.5 10 2.4 2.4 4.8-5",
    "expand": "M14 4h6v6m0-6-6 6M4 14v6h6m-6 0 6-6",
    "close": "m6 6 12 12M6 18 18 6",
    "home": "M3 10 12 3l9 7v10H15v-7H9v7H3z",
    "download": "M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5",
    "terminal": "M3 4h18v16H3zM7 9l3 3-3 3m6 0h4",
    "lock": "M5 10h14v11H5zM8 10V7a4 4 0 1 1 8 0v3m-4 5v2",
    "mesh": "M15 5a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM8 18a3 3 0 1 1-6 0 3 3 0 1 1 6 0Zm14 0a3 3 0 1 1-6 0 3 3 0 1 1 6 0ZM6.5 15 10.5 8M13.5 8l4 7M8 18h8",
    "history": "M3 10a9 9 0 1 1 1 7M3 4v6h6m3-3v5l3 2",
    "file": "M5 3h9l5 5v13H5zM14 3v5h5m-10 5h6m-6 4h5",
    "help": "M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0ZM9.1 9a3 3 0 1 1 4.2 2.65Q12 12.3 12 14m0 3h.01",
    "copy": "M9 9h11v12H9zM5 15H3V3h11v2",
    "check": "m4 12 5 5L20 6",
    "layers": "m12 3 10 5-10 5L2 8Zm-10 9 10 5 10-5M2 16l10 5 10-5",
}

def icon(key):
    if key == 'github':
        return ('<svg class="icon github" aria-hidden="true" viewBox="0 0 24 24" fill="currentColor">'
                '<path d="M12 .7a11.6 11.6 0 0 0-3.67 22.6c.58.1.79-.25.79-.56v-2.16'
                'c-3.23.7-3.9-1.37-3.9-1.37-.52-1.34-1.29-1.7-1.29-1.7-1.05-.72.08-.71.08-.71'
                ' 1.16.08 1.78 1.2 1.78 1.2 1.04 1.77 2.72 1.26 3.39.96.1-.75.4-1.26.74-1.55'
                '-2.57-.29-5.29-1.28-5.29-5.73 0-1.27.45-2.3 1.2-3.12-.12-.3-.52-1.48.11-3.08'
                ' 0 0 .99-.31 3.2 1.19a11 11 0 0 1 5.8 0c2.21-1.5 3.19-1.19 3.19-1.19.64 1.6'
                '.24 2.78.12 3.08.75.82 1.2 1.85 1.2 3.12 0 4.46-2.72 5.43-5.3 5.72.42.36.79'
                ' 1.06.79 2.15v3.19c0 .31.21.67.8.56A11.6 11.6 0 0 0 12 .7"/></svg>')
    return (f'<svg class="icon {key}" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" '
            f'stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="{PATHS[key]}"/></svg>')
