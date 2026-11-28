// Store --------------------------------------------------

/**
 * @template T
 * @typedef {(value: T) => void} Subscriber
 */

/** @typedef {{ immediate?: boolean; signal?: AbortSignal }} SubscribeOpts */

/**
 * @template T
 * @typedef {Pick<Store<T>, "get" | "subscribe">} ReadonlyStore
 */

/** @template T */
export class Store {
  /** @type {T} */
  #value;

  #events = new EventTarget();

  /** @param {T} initial */
  constructor(initial) {
    this.#value = initial;
  }

  /** @returns {T} */
  get() {
    return this.#value;
  }

  /** @param {T} value */
  set(value) {
    if (Object.is(value, this.#value)) return;
    this.#value = value;
    this.#events.dispatchEvent(new Event("change"));
  }

  /** @param {(value: T) => T} fn */
  update(fn) {
    this.set(fn(this.#value));
  }

  /**
   * @param {Subscriber<T>} fn
   * @param {object} [opts]
   * @param {boolean} [opts.immediate]
   * @param {AbortSignal} [opts.signal]
   * @returns {() => void}
   */
  subscribe(fn, opts = {}) {
    if (opts.signal?.aborted) return () => {};

    const listener = () => fn(this.#value);
    this.#events.addEventListener("change", listener, { signal: opts.signal });
    if (opts.immediate) fn(this.#value);
    return () => this.#events.removeEventListener("change", listener);
  }
}

// Base element -------------------------------------------

/**
 * Base class for custom elements. It registers the element, renders it once, and cleans up
 * listeners when the element disconnects.
 *
 * Subclasses follow these conventions:
 *
 * Subclasses must set the `static tag`, otherwise the element will throw when registered.
 *
 * Override `connected()` and `disconnected()` instead of the native callbacks.
 *
 * Pass `this.signal` to any event handlers and other things you set up that support
 * AbortController. The base class then removes them on disconnect.
 *
 * If using the store above, use `this.listen()` for subscribing and automatically unsubscribing.`
 *
 * Read values from server-rendered markup through attribute getters. Take values from scripts
 * through JS properties. Send data out by dispatching a `CustomEvent` on the element.
 *
 * Pass `this` as the event listener. In `handleEvent`, switch on `event.type` and call one
 * `#handle...` method per case.
 *
 * Build the element's DOM in `render()`. The base class calls it on first connect and before
 * `connected()`. It can read attributes and children.
 *
 * Create nodes you keep as refs in field initializers so they always exist. `render()` puts them
 * together.
 *
 * Update the DOM in `#sync(state)`. `state` is an object of optional properties. `#sync` applies
 * only the ones that are set. If an element only renders once or always re-renders everything, it
 * needs only one of `render()` and `#sync()`.
 *
 * Order members like this: `static tag`, fields, then the public API with attributes, properties
 * and methods. Then `// Lifecycle` with the constructor, `connected`, `disconnected`,
 * `handleEvent`, `render` and `#sync`. Then `// Internal` for everything else.
 */
export class BaseElement extends HTMLElement {
  /** @type {string | undefined} */
  static tag;

  static define(tag = this.tag) {
    if (!tag) throw new Error(`${this.name} has no tag`);
    this.tag = tag;
    customElements.define(tag, this);
  }

  #disconnect = new AbortController();

  #rendered = false;

  /** @protected */
  get signal() {
    return this.#disconnect.signal;
  }

  connectedCallback() {
    this.#disconnect = new AbortController();

    if (!this.#rendered) {
      this.render();
      this.#rendered = true;
    }

    this.connected();
  }

  disconnectedCallback() {
    this.#disconnect.abort();
    this.disconnected();
  }

  /** @protected */
  render() {}

  /** @protected */
  connected() {}

  /** @protected */
  disconnected() {}

  /**
   * @template T
   * @param {ReadonlyStore<T>} store
   * @param {Subscriber<T>} fn
   * @protected
   */
  listen(store, fn) {
    store.subscribe(fn, { immediate: true, signal: this.signal });
  }
}
