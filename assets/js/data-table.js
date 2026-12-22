/*
 * Data tables — client-side filtering and sorting for the tables rendered
 * by the zotero-table and showcase-table shortcodes.
 *
 * The tables are plain server-rendered HTML and work without JavaScript
 * (browser find-in-page, native <details> accordions). This script
 * progressively enhances them with the List.js library (MIT license,
 * https://listjs.com), which pages load from the jsDelivr CDN before this
 * file. One List instance is created per .data-table container.
 *
 * Conventions shared with the Hugo partials:
 *   .data-table      container, must have a unique DOM id
 *   .data-search     text input driving substring search
 *   .data-chip       filter button, data-type or data-tag = value to match
 *                    ("" = all)
 *   .data-sort       column header button, data-sort = value name to sort
 *   .data-count      result counter, .data-empty = empty state + reset
 *   .data-list / .data-item   list container and items
 *   item values: .title, .authors, [data-year], [data-type], [data-tags],
 *                .haystack
 */
(function () {
  'use strict';

  function initTable(table) {
    if (!table.id || table.dataset.dataTableInit) return;
    if (typeof List === 'undefined') return;
    table.dataset.dataTableInit = 'true';

    var searchEl = table.querySelector('.data-search');
    var countEl = table.querySelector('.data-count');
    var emptyEl = table.querySelector('.data-empty');
    var sortBtns = Array.prototype.slice.call(table.querySelectorAll('.data-sort'));
    var chips = Array.prototype.slice.call(table.querySelectorAll('.data-chip'));

    var state = { query: '', type: '', tag: '', key: null, dir: null };

    var list = new List(table.id, {
      listClass: 'data-list',
      itemClass: 'data-item',
      valueNames: [
        'title',
        'authors',
        { name: 'year', attr: 'data-year' },
        { name: 'type', attr: 'data-type' },
        { name: 'tags', attr: 'data-tags' },
        'haystack'
      ]
    });

    function applyFilters() {
      list.filter(function (item) {
        var v = item.values();
        if (state.type && v.type !== state.type) return false;
        if (state.tag && String(v.tags || '').split('|').indexOf(state.tag) === -1) return false;
        if (state.query && String(v.haystack || '').indexOf(state.query) === -1) return false;
        return true;
      });
    }

    function refreshMeta() {
      var visible = (list.visibleItems && list.visibleItems.length) || 0;
      var total = list.items.length;
      if (countEl) {
        countEl.textContent =
          visible === total
            ? total + (total === 1 ? ' entry' : ' entries')
            : visible + ' of ' + total;
      }
      if (emptyEl) emptyEl.hidden = visible !== 0;
    }

    list.on('updated', refreshMeta);

    if (searchEl) {
      searchEl.addEventListener('input', function () {
        state.query = this.value.trim().toLowerCase();
        applyFilters();
      });
    }

    chips.forEach(function (chip) {
      chip.addEventListener('click', function () {
        var isTag = chip.hasAttribute('data-tag');
        if (isTag) {
          state.tag = chip.dataset.tag || '';
        } else {
          state.type = chip.dataset.type || '';
        }
        chips.forEach(function (c) {
          if (c.hasAttribute('data-tag') !== isTag) return;
          c.classList.toggle('is-active', c === chip);
        });
        applyFilters();
      });
    });

    sortBtns.forEach(function (btn) {
      btn.addEventListener('click', function () {
        var key = btn.dataset.sort;
        var dir;
        if (state.key === key) {
          dir = state.dir === 'asc' ? 'desc' : 'asc';
        } else {
          dir = btn.dataset.initialDir || 'asc';
        }
        state.key = key;
        state.dir = dir;
        list.sort(key, { order: dir });
        sortBtns.forEach(function (b) {
          var active = b === btn;
          b.classList.toggle('is-asc', active && dir === 'asc');
          b.classList.toggle('is-desc', active && dir === 'desc');
          var cell = b.closest('.data-cell');
          if (cell) {
            if (active) {
              cell.setAttribute('aria-sort', dir === 'asc' ? 'ascending' : 'descending');
            } else {
              cell.removeAttribute('aria-sort');
            }
          }
        });
      });
    });

    var resetBtn = emptyEl ? emptyEl.querySelector('.data-reset') : null;
    if (resetBtn) {
      resetBtn.addEventListener('click', function () {
        state.query = '';
        state.type = '';
        state.tag = '';
        if (searchEl) searchEl.value = '';
        chips.forEach(function (c) {
          var val = c.hasAttribute('data-tag') ? (c.dataset.tag || '') : (c.dataset.type || '');
          c.classList.toggle('is-active', val === '');
        });
        applyFilters();
        if (searchEl) searchEl.focus();
      });
    }

    /* Seed the sort state from the indicator rendered server-side, then
       fill in the counter. */
    sortBtns.forEach(function (b) {
      if (b.classList.contains('is-asc')) {
        state.key = b.dataset.sort;
        state.dir = 'asc';
      } else if (b.classList.contains('is-desc')) {
        state.key = b.dataset.sort;
        state.dir = 'desc';
      }
    });
    refreshMeta();
  }

  function initAll() {
    var tables = document.querySelectorAll('.data-table');
    Array.prototype.forEach.call(tables, initTable);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAll);
  } else {
    initAll();
  }
})();
