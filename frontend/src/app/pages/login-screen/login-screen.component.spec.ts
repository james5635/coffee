import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { LoginScreenService } from '../../services/login-screen.service';
import { LoginScreenComponent } from './login-screen.component';

describe('LoginScreenComponent', () => {
  let service: {
    list: ReturnType<typeof vi.fn>;
    upload: ReturnType<typeof vi.fn>;
    setActive: ReturnType<typeof vi.fn>;
    delete: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    service = {
      list: vi.fn().mockResolvedValue([
        { id: '1', imageUrl: '/login-screen/a.png', altText: '', isActive: true, createdAt: '2026-01-01T00:00:00Z' },
        { id: '2', imageUrl: '/login-screen/b.png', altText: '', isActive: false, createdAt: '2026-01-02T00:00:00Z' },
      ]),
      upload: vi.fn(),
      setActive: vi.fn().mockResolvedValue({ id: '2', imageUrl: '/login-screen/b.png', altText: '', isActive: true, createdAt: '2026-01-02T00:00:00Z' }),
      delete: vi.fn().mockResolvedValue(undefined),
    };
  });

  async function setup() {
    return render(LoginScreenComponent, {
      providers: [{ provide: LoginScreenService, useValue: service }],
    });
  }

  it('lists images with the active one badged', async () => {
    await setup();
    expect(await screen.findByText('Active')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Set active' })).toBeTruthy();
  });

  it('uploads the selected file and refreshes the list', async () => {
    service.upload.mockResolvedValue({
      id: '3', imageUrl: '/login-screen/c.png', altText: '', isActive: false, createdAt: '2026-01-03T00:00:00Z',
    });
    await setup();
    const input = document.querySelector('#loginImage') as HTMLInputElement;
    const file = new File(['x'], 'hero.png', { type: 'image/png' });
    fireEvent.change(input, { target: { files: [file] } });
    fireEvent.click(screen.getByRole('button', { name: 'Upload image' }));
    await waitFor(() => expect(service.upload).toHaveBeenCalledWith(file));
    expect(service.list.mock.calls.length).toBeGreaterThan(1);
  });

  it('sets an image active', async () => {
    await setup();
    fireEvent.click(await screen.findByRole('button', { name: 'Set active' }));
    await waitFor(() => expect(service.setActive).toHaveBeenCalledWith('2'));
  });

  it('deletes an image', async () => {
    await setup();
    fireEvent.click((await screen.findAllByRole('button', { name: 'Delete' }))[0]);
    await waitFor(() => expect(service.delete).toHaveBeenCalledWith('1'));
  });

  it('shows an error when the list fails', async () => {
    service.list.mockRejectedValue(new Error('FORBIDDEN: not allowed'));
    await setup();
    expect(await screen.findByText(/FORBIDDEN/)).toBeTruthy();
  });
});
