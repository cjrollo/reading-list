import { ComponentFixture, TestBed } from '@angular/core/testing';

import { LabelEditor } from './label-editor';

describe('LabelEditor', () => {
  let fixture: ComponentFixture<LabelEditor>;
  let changes: string[][];

  beforeEach(async () => {
    fixture = TestBed.createComponent(LabelEditor);
    fixture.componentRef.setInput('heading', 'Tags');
    fixture.componentRef.setInput('chosen', ['Desert']);
    fixture.componentRef.setInput('known', [
      { id: '1', name: 'Desert', count: 1 },
      { id: '2', name: 'Book club', count: 0 },
    ]);
    changes = [];
    fixture.componentInstance.changed.subscribe((names) => changes.push(names));
    await fixture.whenStable();
  });

  const element = () => fixture.nativeElement as HTMLElement;

  it('suggests only labels that aren’t chosen yet', () => {
    const options = [...element().querySelectorAll('option')].map((o) => o.value);
    expect(options).toEqual(['Book club']);
  });

  it('adds what was typed, and ignores blanks', async () => {
    const input = element().querySelector('input')!;
    for (const text of ['  ', ' Sand ']) {
      input.value = text;
      input.dispatchEvent(new Event('input'));
      await fixture.whenStable();
      element().querySelector('form')!.dispatchEvent(new Event('submit'));
      await fixture.whenStable();
    }
    expect(changes).toEqual([['Desert', 'Sand']]);
    expect(input.value).toBe('');
  });

  it('removes a label', () => {
    element().querySelector<HTMLButtonElement>('[aria-label="Remove Desert"]')!.click();
    expect(changes).toEqual([[]]);
  });
});
