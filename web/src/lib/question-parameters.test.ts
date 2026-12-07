import { test } from 'node:test';
import assert from 'node:assert/strict';
import { setSimpleParameter, setPriceRange, setAnswerContent } from './question-parameters.ts';
import type { Question } from './types.ts';
const original: Question = {
  id: 'q',
  price: 100,
  type: 'secret',
  info: { sources: ['Book'], extension: '<keep/>' },
  right: ['Answer'],
  params: [
    { name: 'unknown', type: 'simple', value: 'preserve' },
    { name: 'question', type: 'content', items: [{ type: 'text', value: 'Question' }] }
  ]
};
test('supported editor parameter updates preserve imported and unrelated question data', () => {
  const result = setSimpleParameter(original, 'selectionMode', 'exceptCurrent');
  assert.deepEqual(result.params[0], { name: 'unknown', type: 'simple', value: 'preserve' });
  assert.deepEqual(result.params[2], {
    name: 'selectionMode',
    type: 'simple',
    value: 'exceptCurrent'
  });
  assert.equal(original.params.length, 2);
  assert.deepEqual(result.info, original.info);
});
test('secret price range retains an explicit zero step and can be removed without replacing content', () => {
  const withRange = setPriceRange(original, { minimum: 100, maximum: 550, step: 0 });
  assert.deepEqual(withRange.params[2], {
    name: 'price',
    type: 'numberSet',
    number_set: { minimum: 100, maximum: 550, step: 0 }
  });
  assert.deepEqual(setPriceRange(withRange, null).params, original.params);
});
test('editing answer explanation changes only answer content, preserving correct answer variants', () => {
  const result = setAnswerContent(original, 'Explanation');
  assert.deepEqual(result.right, ['Answer']);
  assert.deepEqual(result.params.at(-1), {
    name: 'answer',
    type: 'content',
    items: [{ type: 'text', value: 'Explanation' }]
  });
  assert.equal(
    setSimpleParameter(result, 'answerDuration', '').params.some(
      (p) => p.name === 'answerDuration'
    ),
    false
  );
});
test('select format creates editable options and preserves the existing answer as an option', () => {
  const selected = setSimpleParameter(original, 'answerType', 'select');
  assert.deepEqual(selected.right, ['A']);
  assert.deepEqual(selected.params.find((p) => p.name === 'answerOptions')?.params, [
    { name: 'A', type: 'content', items: [{ type: 'text', value: 'Answer' }] },
    { name: 'B', type: 'content', items: [{ type: 'text', value: '' }] }
  ]);
  assert.deepEqual(original.right, ['Answer']);
});
test('returning from choice to text preserves answer labels and removes choice parameters', () => {
  const selected = structuredClone(original);
  selected.right = ['A'];
  selected.params.push(
    { name: 'answerType', value: 'select' },
    {
      name: 'answerOptions',
      type: 'group',
      params: [
        { name: 'A', type: 'content', items: [{ type: 'text', value: 'Художник' }] },
        { name: 'B', type: 'content', items: [{ type: 'text', value: 'Нейросеть' }] }
      ]
    }
  );
  for (const mode of ['', 'text']) {
    const result = setSimpleParameter(selected, 'answerType', mode);
    assert.deepEqual(result.right, ['Художник']);
    assert.deepEqual(result.wrong, ['Нейросеть']);
    assert.equal(
      result.params.some((p) => p.name === 'answerOptions'),
      false
    );
    assert.deepEqual(result.params[1], original.params[1]);
  }
});
