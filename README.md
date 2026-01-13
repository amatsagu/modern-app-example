## Modern, almost "native" (feeling) app example

This repository shows very simple, barebone usage of WebView combined with local HTTP server. Idea itself is nothing new and is extremely simple and yet most apps prefers to blindly use bloated Electron for most basic apps.

In modern world - it's often required to write new apps with support for multiple OS in mind. There exists "native" cross-platform libraries but all of them deal with problems like poor documentation, lack of updates (outdtaed, potentially unsafe source code), limited functionality... Being perfectly honest - your only choice is either to write custom renderer or use web technologies to create modern looking, pretty & cross-platform supported GUI apps. Writing custom renderer using OpenGL/Vulcan/WebGPU means a lot of work, much simpler option is leveraging WebView which is easy to use + already available on most systems.

Example apps that uses custom renderer: Blender, UnrealEngine <br>
Example apps that uses WebView, Electron: Spotify, Discord

### Benchmark vs. common alternatives
I've created a simple, CRUD library application which allows reading/adding/deleting books (SQLite, controlled using bridges or HTTP requests otherwise) in multiple web "tools":
|         **Metric**         |             **Why It Matters**            | **Wails v2 (Go) 🔵** | **WebView + HTTP (Go) 🟣** | **Tauri (Rust) 🔴** | **Electron (NodeJS) 🟢** | **Winner** |
|:--------------------------:|:-----------------------------------------:|:----------------:|:-------------------------:|:------------------:|:-----------------------:|:----------:|
|    **Project Init Time**   | How fast can I start building             | ~6s              | ~2.5s                     | ~9s                | ~13.5s                  | 🟣          |
|   **Initial Full Build**   | First full prod/release (no cache)        | 1m32s            | 27s2s                     | 16m7s              | 4m57s                   | 🟣          |
| **Backend Change Rebuild** | Simulates updating logic                  | 5s               | 4.8s                      | 1m13s              | 39s                     | 🟣          |
|    **JS Change Rebuild**   | Simulates a small UI tweak                | 4.3s             | 2.1s                      | 43s                | 1.9s                    | 🟢          |
|        **CPU Usage**       | CPU % usage at launch `gtime`             | 12%              | 10%                       | 12%                | 23%                     | 🟣*, 🔴/🔵    |
|   **Memory Usage (RAM)**   | Noticed max app allocation during runtime | ~60MB            | ~43MB                     | ~55MB              | ~320MB                  | 🟣*, 🔴      |
|       **Binary Size**      | Final output for distribution             | 7.3MB            | 23.8MB (???)              | 8.1MB              | ❌                       | 🔵          |
|     **Time to launch**     | How long final app takes to fully load    | ~0.7s            | ~0.3s                     | ~0.6s              | ~1.5s                   | 🟣*         |

It was only quick, not in depth set of tests so take results with grain of salt. Tested with Thinkpad P14s gen2 (8/16 CPU AMD, 24GB RAM, plugged to power) on CachyOS. I would like to mention that Electron and Wails (v2) versions felt less snappy than rest.

\* WebView + HTML concept naturally gains edge in some metrics because it had less work to do (for example no auto IPC). It's difficult to say if it gonna still be better if we tried adding 1:1 all the extra features.

### Quick feature comparison
|                **Feature**                |              **Wails v2 (Go) 🔵**             |            **WebView + HTTP (Go) 🟣**            |        **Tauri (Rust) 🔴**       | **Electron (NodeJS) 🟢** |
|:-----------------------------------------:|:-----------------------------------------:|:-----------------------------------------------:|:-------------------------------:|:-----------------------:|
|        **Frontend file structure**        | Hard to modify                            | You define how it's supposed to look like       | Hard to modify                  | Mostly easy to edit     |
|      **UI <=> Backend communication**     | JSON-RPC style over WS-like bridge (fast) | HTTP (slow) or WS (fast)                         | Commands & Events (mostly fast) | IPC (slow)              |
|        **Multiple window support**        | ✅ (v3)                                    | 🌀                 | ✅                               | ✅                       |
|           **Trace icon support**          | ✅                                         | ❌ (probably can be solved with other small lib) | ✅                               | ✅                       |
|       **Installable as system app**       | ✅                                         | ✅                                               | ✅                               | ✅                       |
| **Can be hidden to background processes** | ✅                                         | ❌                                               | ✅                               | ✅                       |

🌀 - It's possible but complicated. WebView, in C implementation appears to use thread local storage so it's best to spawn first, main webview window from main, starting thread and then each next from own goroutine but new window can only be controlled within same thread. Some sources says it requires using `runtime.LockOSThread()` at start of goroutine to ensure it continues to use same thread no matter what.

My personal opinion is that most electron apps we use today could be introduced in any of them, however my recommendation would be:
- Use 🟣 for simple apps (single binary alternative to PWA?).
- Use 🔵 for more complex apps.
- Use 🔴 for very complex, heavy apps or if you want max reliability over long period of time (you should consider "native" library at this point anyway).
- I find no good moment to ever recommend NodeJS, it always seems to be just worse option.

All of them can fully support any JS or CSS library/framework. Add Vite for live reloading.

Many Electron apps feels slow but it seems that using web technologies as this easy & fast way for making pretty applications is not necessarily evil. Optimizing code hot paths + switching from Electron to any higher compared option may be enough for those apps to feel responsive again.
