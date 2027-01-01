import ModelSelector from '@/components/play/ModelSelector';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

describe('ModelSelector', () => {
    it('posts model change through onChange', () => {
        const onChange = vi.fn();
        render(
            <ModelSelector model="llama3" models={['llama3', 'mistral']} onChange={onChange} />,
        );
        fireEvent.change(screen.getByTestId('model-selector'), { target: { value: 'mistral' } });
        expect(onChange).toHaveBeenCalledWith('mistral');
    });
});