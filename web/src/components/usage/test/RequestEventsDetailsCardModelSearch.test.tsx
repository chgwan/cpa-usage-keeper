// @vitest-environment happy-dom

import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '@/i18n';
import { RequestEventsTestCard } from './requestEventsFixtures';

describe('RequestEventsDetailsCard model search', () => {
  let container: HTMLDivElement;
  let root: Root;
  const onModelFilterChange = vi.fn();
  const onSourceFilterChange = vi.fn();
  const modelOptions = ['claude-sonnet-4', 'gpt-5', 'gpt-5-mini', 'gemini-2.5-pro'];
  const sortedModelOptions = ['gpt-5', 'gpt-5-mini', 'claude-sonnet-4', 'gemini-2.5-pro'];

  beforeEach(async () => {
    globalThis.IS_REACT_ACT_ENVIRONMENT = true;
    await i18n.changeLanguage('en');
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    function TestCard() {
      const [modelFilter, setModelFilter] = React.useState('claude-sonnet-4');
      const [sourceFilter, setSourceFilter] = React.useState('__all__');
      return <RequestEventsTestCard
        events={[]}
        modelOptions={modelOptions}
        sourceOptions={[{ value: 'auth-1', label: 'fallback-1', displayName: 'Team source' }, { value: 'auth-2', label: 'Other source' }]}
        modelFilter={modelFilter}
        sourceFilter={sourceFilter}
        onModelFilterChange={(model) => {
          onModelFilterChange(model);
          setModelFilter(model);
        }}
        onSourceFilterChange={(source) => { onSourceFilterChange(source); setSourceFilter(source); }}
      />;
    }
    await act(async () => root.render(<TestCard />));
  });

  afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.clearAllMocks();
  });

  const triggerByLabel = (label: string) =>
    container.querySelector<HTMLButtonElement>(`button[aria-haspopup="listbox"][aria-label^="${label}:"]`)!;
  const trigger = () => triggerByLabel('Model');
  const searchInput = () => document.querySelector<HTMLInputElement>('input[role="combobox"]')!;
  const options = () => Array.from(document.querySelectorAll('[role="option"]')).map((node) => node.textContent);
  const openMenu = async () => {
    await act(async () => trigger().click());
    expect(trigger().getAttribute('aria-expanded')).toBe('true');
    expect(searchInput()).not.toBeNull();
  };
  const typeQuery = async (query: string) => {
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(searchInput(), query);
      searchInput().dispatchEvent(new Event('input', { bubbles: true }));
    });
  };

  it('filters names locally without changing the query until a model is selected', async () => {
    expect(trigger().textContent).toBe('claude-sonnet-4');
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    await openMenu();
    expect(trigger().textContent).toBe('claude-sonnet-4');
    expect(document.activeElement).toBe(searchInput());
    expect(document.querySelector('[role="listbox"] input')).toBeNull();
    expect(document.querySelectorAll('input[role="combobox"]')).toHaveLength(1);
    await typeQuery(' GPT-5 ');
    expect(options()).toEqual(['gpt-5', 'gpt-5-mini']);
    expect(onModelFilterChange).not.toHaveBeenCalled();
    expect(searchInput().value).toBe(' GPT-5 ');
    expect(trigger().textContent).toBe('claude-sonnet-4');

    await act(async () => document.querySelectorAll<HTMLButtonElement>('[role="option"]')[1].click());
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('gpt-5-mini');
    expect(trigger().textContent).toBe('gpt-5-mini');
    expect(document.querySelector('[role="listbox"]')).toBeNull();
    expect(document.activeElement).toBe(trigger());
  });

  it('shows an empty result, preserves the selection on Escape, and resets search when reopened', async () => {
    await openMenu();
    await typeQuery('missing-model');
    expect(options()).toEqual([]);
    expect(document.body.textContent).toContain('No matching models');
    await act(async () => searchInput().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })));
    expect(onModelFilterChange).not.toHaveBeenCalled();
    await act(async () => searchInput().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })));
    expect(document.activeElement).toBe(trigger());
    expect(trigger().textContent).toBe('claude-sonnet-4');
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    await openMenu();
    expect(searchInput().value).toBe('');
    expect(options()).toEqual(['All', ...sortedModelOptions]);
    expect(document.querySelector('[role="option"][aria-selected="true"]')?.textContent).toBe('claude-sonnet-4');
    await act(async () => document.querySelector<HTMLButtonElement>('[role="option"]')!.click());
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('__all__');
    expect(trigger().textContent).toBe('All');
  });

  it('keeps the status dropdown without a search input', async () => {
    for (const label of ['Status']) {
      const button = triggerByLabel(label);
      await act(async () => button.click());
      expect(document.querySelector('[role="listbox"]')).not.toBeNull();
      expect(document.querySelector('input[role="combobox"]')).toBeNull();
      expect(trigger().getAttribute('aria-expanded')).toBe('false');
      await act(async () => button.click());
    }
  });

  it.each([
    ['Source', ' TEAM ', 'Team source', 'auth-1', onSourceFilterChange],
  ] as const)('searches %s display names locally and commits the option ID', async (label, query, displayName, value, onChange) => {
    const control = triggerByLabel(label);
    await act(async () => control.click());
    const type = async (text: string) => {
      await act(async () => {
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(searchInput(), text);
        searchInput().dispatchEvent(new Event('input', { bubbles: true }));
      });
    };
    await type('missing-option');
    expect(options()).toEqual([]);
    expect(document.body.textContent).toContain('No matching sources');
    await type(query);
    expect(options()).toEqual([displayName]);
    expect(onChange).not.toHaveBeenCalled();
    await act(async () => searchInput().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true })));
    expect(onChange).not.toHaveBeenCalled();
    await act(async () => searchInput().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(value);
    expect(control.textContent).toBe(displayName);
    await act(async () => control.click());
    expect(searchInput().value).toBe('');
    expect(options()).toHaveLength(3);
    await type('draft');
    await act(async () => searchInput().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })));
    expect(control.textContent).toBe(displayName);
    expect(onChange).toHaveBeenCalledTimes(1);
  });

  it('only offers Model, Source and Status filters', () => {
    expect(Array.from(container.querySelectorAll('button[aria-haspopup="listbox"][aria-label]'))
      .map((node) => node.getAttribute('aria-label')!.split(':')[0])
      .filter((name) => ['Model', 'API Key', 'Source', 'Status'].includes(name)))
      .toEqual(['Model', 'Source', 'Status']);
  });

  it.each(['Model', 'Source', 'Status'])('does not open %s from its caption or surrounding space', async (label) => {
    const control = triggerByLabel(label);
    const caption = Array.from(container.querySelectorAll('span')).find((node) => node.textContent === label)!;

    for (const target of [caption, caption.parentElement!]) {
      await act(async () => target.click());
      expect(control.getAttribute('aria-expanded')).toBe('false');
      expect(document.querySelector('[role="listbox"]')).toBeNull();
    }

    await act(async () => control.click());
    expect(control.getAttribute('aria-expanded')).toBe('true');
    await act(async () => (searchInput() ?? control).dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })));
    await act(async () => {
      control.focus();
      control.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }));
    });
    expect(control.getAttribute('aria-expanded')).toBe('true');
    expect(onModelFilterChange).not.toHaveBeenCalled();
  });

  it('supports keyboard selection without intercepting text editing or IME confirmation', async () => {
    await openMenu();
    await typeQuery('gpt');
    const keyDown = async (key: string, isComposing = false, target: HTMLElement = searchInput()) => {
      const event = new KeyboardEvent('keydown', { key, isComposing, bubbles: true, cancelable: true });
      await act(async () => target.dispatchEvent(event));
      return event;
    };
    const highlighted = () => document.getElementById(searchInput().getAttribute('aria-activedescendant')!)?.textContent;

    expect(highlighted()).toBe('gpt-5');
    await keyDown('ArrowDown');
    expect(highlighted()).toBe('gpt-5-mini');
    await keyDown('ArrowUp');
    expect(highlighted()).toBe('gpt-5');
    for (const key of [' ', 'Home', 'End']) {
      expect((await keyDown(key)).defaultPrevented).toBe(false);
    }
    await keyDown('Enter', true);
    expect(onModelFilterChange).not.toHaveBeenCalled();
    await keyDown('Enter');
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('gpt-5');
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    expect(trigger().textContent).toBe('gpt-5');

    await keyDown('ArrowDown', false, trigger());
    expect(trigger().getAttribute('aria-expanded')).toBe('true');
    await typeQuery('gemini');
    expect((await keyDown('Tab')).defaultPrevented).toBe(false);
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    expect(trigger().textContent).toBe('gpt-5');
    expect(document.activeElement).toBe(trigger());
  });

  it('restores the selected model on outside click or blur without committing draft text', async () => {
    await openMenu();
    await typeQuery('gemini');
    const source = triggerByLabel('Source');
    await act(async () => {
      source.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }));
      source.focus();
    });
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    expect(trigger().textContent).toBe('claude-sonnet-4');
    expect(document.activeElement).toBe(source);
    expect(onModelFilterChange).not.toHaveBeenCalled();

    await openMenu();
    await typeQuery('gpt');
    await typeQuery('');
    expect(options()).toEqual(['All', ...sortedModelOptions]);
    await act(async () => searchInput().blur());
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
    expect(trigger().textContent).toBe('claude-sonnet-4');
    expect(onModelFilterChange).not.toHaveBeenCalled();
  });
});

describe('RequestEventsDetailsCard model glob filter', () => {
  let container: HTMLDivElement;
  let root: Root;
  const onModelFilterChange = vi.fn();
  const globModelOptions = ['claude-opus-5', 'claude-fable', 'claude-sonnet-4', 'gpt-5', 'gpt-5-mini'];

  const renderCard = async (initialModel = 'claude-sonnet-4', modelOptions = globModelOptions) => {
    function TestCard() {
      const [modelFilter, setModelFilter] = React.useState(initialModel);
      return <RequestEventsTestCard
        events={[]}
        modelOptions={modelOptions}
        modelFilter={modelFilter}
        onModelFilterChange={(model) => {
          onModelFilterChange(model);
          setModelFilter(model);
        }}
      />;
    }
    await act(async () => root.render(<TestCard />));
  };

  beforeEach(async () => {
    globalThis.IS_REACT_ACT_ENVIRONMENT = true;
    await i18n.changeLanguage('en');
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
  });

  afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.clearAllMocks();
  });

  const trigger = () => container.querySelector<HTMLButtonElement>('button[aria-haspopup="listbox"][aria-label^="Model:"]')!;
  const input = () => document.querySelector<HTMLInputElement>('input[role="combobox"]')!;
  const listboxOptions = () => Array.from(document.querySelectorAll<HTMLButtonElement>('[role="listbox"][aria-label="Model"] [role="option"]'));
  const optionLabels = () => listboxOptions().map((node) => node.querySelector('span')?.textContent ?? node.textContent);
  const openInput = async () => {
    await act(async () => trigger().click());
  };
  const typeQuery = async (query: string) => {
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input(), query);
      input().dispatchEvent(new Event('input', { bubbles: true }));
    });
  };

  it('offers the wildcard pattern first with matching concrete models and commits on Enter', async () => {
    await renderCard('claude-sonnet-4');
    await openInput();
    await typeQuery(' claude-* ');

    expect(optionLabels()).toEqual(['claude-*', 'claude-fable', 'claude-opus-5', 'claude-sonnet-4']);
    expect(listboxOptions()[0].textContent).toContain('Wildcard');
    expect(document.getElementById(input().getAttribute('aria-activedescendant')!)).toBe(listboxOptions()[0]);

    await act(async () => input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })));
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('claude-*');
    expect(trigger().textContent).toBe('claude-*');
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
  });

  it('offers and commits wildcard patterns matching zero known models', async () => {
    await renderCard('gpt-5');
    await openInput();
    await typeQuery('o3-*');

    expect(optionLabels()).toEqual(['o3-*']);
    expect(listboxOptions()[0].textContent).toContain('Wildcard');

    await act(async () => input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })));
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('o3-*');
    expect(trigger().textContent).toBe('o3-*');
  });

  it('does not duplicate the wildcard option when typing the already-selected pattern', async () => {
    await renderCard('claude-*');
    await openInput();
    await typeQuery('claude-*');

    expect(optionLabels()).toEqual(['claude-*', 'claude-fable', 'claude-opus-5', 'claude-sonnet-4']);
  });

  it('allows selecting a concrete matched model while previewing a glob pattern', async () => {
    await renderCard('gpt-5');
    await openInput();
    await typeQuery('claude-*');

    await act(async () => listboxOptions()[1].click());
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('claude-fable');
    expect(trigger().textContent).toBe('claude-fable');
  });

  it('supports single-character ? glob patterns', async () => {
    await renderCard('gpt-5', ['gpt-5', 'gpt-5-mini', 'gpt-5-nano']);
    await openInput();
    await typeQuery('gpt-5-????');

    expect(optionLabels()).toEqual(['gpt-5-????', 'gpt-5-mini', 'gpt-5-nano']);
    await act(async () => input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })));
    expect(onModelFilterChange).toHaveBeenCalledExactlyOnceWith('gpt-5-????');
  });

  it('reopens with selected wildcard right after All and restores on Escape', async () => {
    await renderCard('claude-*');
    await openInput();

    expect(optionLabels()).toEqual(['All', 'claude-*', 'gpt-5', 'gpt-5-mini', 'claude-fable', 'claude-opus-5', 'claude-sonnet-4']);
    expect(listboxOptions()[1].getAttribute('aria-selected')).toBe('true');
    expect(listboxOptions()[1].textContent).toContain('Wildcard');

    await typeQuery('o3-*');
    await act(async () => input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })));
    expect(trigger().textContent).toBe('claude-*');
    expect(trigger().getAttribute('aria-expanded')).toBe('false');
  });
});
