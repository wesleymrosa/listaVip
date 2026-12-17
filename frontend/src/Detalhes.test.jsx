import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import Detalhes from './Detalhes';
import { apiFetch } from './api';

vi.mock('./api', () => ({
  API_URL: 'http://api.test/api',
  apiFetch: vi.fn(),
}));
vi.mock('jspdf', () => ({ default: vi.fn() }));
vi.mock('jspdf-autotable', () => ({ default: vi.fn() }));

const jsonResponse = (body, status = 200) => ({
  ok: status >= 200 && status < 300,
  status,
  json: async () => body,
  text: async () => JSON.stringify(body),
});

function renderDetalhes() {
  return render(
    <MemoryRouter initialEntries={['/eventos/1']}>
      <Routes>
        <Route path="/eventos/:id" element={<Detalhes />} />
      </Routes>
    </MemoryRouter>
  );
}

describe('formulário de adicionar convidado', () => {
  beforeEach(() => {
    apiFetch.mockReset();
  });

  it('envia nome e RG e mostra o convidado na lista', async () => {
    apiFetch
      .mockResolvedValueOnce(jsonResponse({
        evento: { id: 1, nome: 'Festa', local: 'Clube', data: '2026-12-31', horario: '22:00' },
        convidados: null,
      }))
      .mockResolvedValueOnce(jsonResponse({ id: 10, nome: 'Maria Silva', rg: '123456', evento_id: 1 }, 201));

    const user = userEvent.setup();
    renderDetalhes();

    expect(await screen.findByText('A lista de convidados ainda está vazia.')).toBeInTheDocument();

    await user.type(screen.getByPlaceholderText('Nome do Convidado'), 'Maria Silva');
    await user.type(screen.getByPlaceholderText('RG ou CPF'), '123456');
    await user.click(screen.getByRole('button', { name: /adicionar à lista/i }));

    expect(await screen.findByText('Maria Silva')).toBeInTheDocument();
    expect(screen.getByText('123456')).toBeInTheDocument();

    expect(apiFetch).toHaveBeenLastCalledWith(
      'http://api.test/api/eventos/1/convidados',
      expect.objectContaining({ method: 'POST' })
    );
    const body = JSON.parse(apiFetch.mock.calls[1][1].body);
    expect(body).toEqual({ nome: 'Maria Silva', rg: '123456' });

    await waitFor(() => {
      expect(screen.getByPlaceholderText('Nome do Convidado')).toHaveValue('');
    });
  });
});
