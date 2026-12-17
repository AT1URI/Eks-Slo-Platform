import { render, screen, waitFor } from '@testing-library/react';
import App from './App';

beforeEach(() => {
  global.fetch = jest.fn(() =>
    Promise.resolve({
      ok: true,
      json: () =>
        Promise.resolve([
          {
            id: 'kubernetes',
            title: 'Kubernetes',
            description: 'Container orchestration',
          },
        ]),
    })
  );
});

afterEach(() => {
  jest.resetAllMocks();
});

test('renders navigation and loads topics', async () => {
  render(<App />);
  expect(screen.getByText(/DevOps Learning Platform/i)).toBeInTheDocument();
  expect(screen.getByText(/Manage Questions/i)).toBeInTheDocument();

  await waitFor(() => {
    expect(screen.getByText('Kubernetes')).toBeInTheDocument();
  });
});
