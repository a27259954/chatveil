// Runs in every page and frame of an overlay window before the page's own
// scripts: volume control, and the frame for moving the window around.
(() => {
  let volume = /*VOLUME*/ 0;

  // Media elements: the page keeps seeing the volume it has set itself.
  const media = HTMLMediaElement.prototype;
  const native = Object.getOwnPropertyDescriptor(media, 'volume');
  const play = media.play;
  const wanted = new WeakMap();
  const routed = new WeakSet(); // plays through Web Audio, which is adjusted below
  const playing = new Set();
  const adjust = (el) => native.set.call(el, (wanted.get(el) ?? 1) * (routed.has(el) ? 1 : volume));
  const track = (el) => {
    adjust(el);
    playing.add(el);
  };
  Object.defineProperty(media, 'volume', {
    ...native,
    get() { return wanted.get(this) ?? 1; },
    set(v) {
      native.set.call(this, v); // throws if it is out of range
      wanted.set(this, Number(v));
      adjust(this);
    },
  });
  media.play = function () {
    track(this);
    return play.call(this);
  };
  document.addEventListener('play', (e) => track(e.target), true); // autoplay attribute
  for (const type of ['ended', 'emptied']) document.addEventListener(type, (e) => playing.delete(e.target), true);

  // Web Audio: put a gain in front of the speakers.
  const outputs = new Map();
  const { connect, disconnect } = AudioNode.prototype;
  const output = (node) => {
    if (!(node instanceof AudioDestinationNode) || !(node.context instanceof AudioContext)) return node;
    let gain = outputs.get(node);
    if (!gain) {
      gain = new GainNode(node.context, { gain: volume });
      connect.call(gain, node);
      outputs.set(node, gain);
    }
    return gain;
  };
  AudioNode.prototype.connect = function (to, ...rest) {
    connect.call(this, output(to), ...rest);
    return to instanceof AudioNode ? to : undefined;
  };
  AudioNode.prototype.disconnect = function (...args) {
    return disconnect.apply(this, args.map(output));
  };
  const createSource = AudioContext.prototype.createMediaElementSource;
  AudioContext.prototype.createMediaElementSource = function (el) {
    const node = createSource.call(this, el);
    routed.add(el);
    adjust(el);
    return node;
  };

  // Text to speech
  const speak = speechSynthesis.speak;
  SpeechSynthesis.prototype.speak = function (words) {
    words.volume = Math.max(0, words.volume) * volume;
    return speak.call(this, words);
  };

  const KEY = 'chatveil-volume'; // a number sets the volume, null asks for it
  const broadcast = () => {
    for (let i = 0; i < frames.length; i++) frames[i].postMessage({ [KEY]: volume }, '*');
  };
  const listen = () => addEventListener('message', (e) => {
    const value = e.data?.[KEY];
    if (value === undefined) return;
    e.stopImmediatePropagation();
    if (value === null) e.source.postMessage({ [KEY]: volume }, '*');
    else if (window !== top && e.source === parent) setVolume(value);
  });
  function setVolume(v) {
    volume = v;
    for (const el of playing) adjust(el);
    for (const gain of outputs.values()) gain.gain.value = v;
    broadcast();
  }

  // Runs f when the page has begun, but before its first script.
  const onBegin = (f) => new MutationObserver((_, observer) => {
    if (!document.documentElement) return;
    observer.disconnect();
    f();
  }).observe(document, { childList: true });

  if (window !== top) {
    listen();
    parent.postMessage({ [KEY]: null }, '*');
    if (parent !== top) return;
    // The same defaults as a browser source in OBS.
    const sheet = new CSSStyleSheet();
    sheet.replaceSync(':root { color-scheme: normal !important; } html, body { background: transparent !important; overflow: hidden !important; } body { margin: 0; }');
    onBegin(() => document.adoptedStyleSheets.push(sheet)); // any earlier and it gets lost
    return;
  }
  if (!location.protocol.startsWith('http')) return; // still on the way to the page

  // Like in OBS, the page has a size of its own and is scaled to the window.
  // That takes a frame, and Twitch only allows its own pages to frame its alert
  // box. So the page is replaced by an empty one that frames it, before any of
  // its scripts run. Calling stop() or replacing it any earlier leaves a
  // document that is never drawn.
  onBegin(() => {
    document.open();
    document.write('<!doctype html><body style="background: transparent; overflow: hidden">');
    document.close();
    listen(); // document.open() removes listeners
    show();
  });

  function show() {
    const page = document.createElement('iframe');
    page.src = location.href;
    page.allow = 'autoplay';
    document.body.append(page);

    let pageWidth = /*WIDTH*/ 0;
    function fit() {
      const scale = pageWidth ? innerWidth / pageWidth : 1;
      page.style.cssText = `position: fixed; left: 0; top: 0; border: 0; transform-origin: 0 0;
        width: ${innerWidth / scale}px; height: ${innerHeight / scale}px; transform: scale(${scale});`;
    }
    addEventListener('resize', fit);
    fit();

    // The frame for moving and resizing the window.
    let handle;
    function showFrame(name) {
      handle?.remove();
      if (!name) return;
      handle = document.createElement('div');
      handle.style.cssText = `position: fixed; inset: 0; display: grid; place-items: center; box-sizing: border-box; user-select: none;
        border: 2px solid #a78bfa; background: #14141899; color: #ededf0; font: 600 16px "Segoe UI", sans-serif;`;
      handle.textContent = name;
      const edge = (e) => {
        const y = e.clientY < 14 ? 'n' : e.clientY > innerHeight - 14 ? 's' : '';
        const x = e.clientX < 14 ? 'w' : e.clientX > innerWidth - 14 ? 'e' : '';
        return y + x && `${y}${x}-resize`;
      };
      handle.onmousemove = (e) => { handle.style.cursor = edge(e) || 'move'; };
      handle.onmousedown = (e) => {
        if (e.button === 0) chrome.webview.postMessage(edge(e) ? `wails:resize:${edge(e)}` : 'wails:drag');
      };
      document.body.append(handle);
    }

    window.__chatveil = (state) => {
      pageWidth = state.pageWidth;
      fit();
      setVolume(state.volume);
      showFrame(state.frame);
    };
    chrome.webview.postMessage('wails:runtime:ready');
  }
})();
