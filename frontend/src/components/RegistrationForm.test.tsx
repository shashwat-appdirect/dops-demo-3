import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor, act } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import RegistrationForm from './RegistrationForm'
import { api } from '../services/api'

// Mock the API service
vi.mock('../services/api', () => ({
  api: {
    getAttendeeCount: vi.fn(),
    register: vi.fn(),
  },
}))

describe('RegistrationForm', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    ;(api.getAttendeeCount as any).mockResolvedValue({ count: 10 })
  })

  it('should render the registration form', async () => {
    await act(async () => {
      render(<RegistrationForm />)
    })
    expect(screen.getByText('Register Now')).toBeInTheDocument()
    expect(screen.getByLabelText(/name/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/email/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/designation/i)).toBeInTheDocument()
  })

  it('should display attendee count', async () => {
    await act(async () => {
      render(<RegistrationForm />)
    })
    await waitFor(() => {
      expect(screen.getByText('10')).toBeInTheDocument()
    })
  })

  it('should submit form with valid data', async () => {
    const user = userEvent.setup()
    ;(api.register as any).mockResolvedValue({
      id: '1',
      name: 'John Doe',
      email: 'john@example.com',
      designation: 'Engineer',
      registeredAt: '2024-01-01T00:00:00Z',
    })

    await act(async () => {
      render(<RegistrationForm />)
    })

    await user.type(screen.getByLabelText(/name/i), 'John Doe')
    await user.type(screen.getByLabelText(/email/i), 'john@example.com')
    await user.selectOptions(screen.getByLabelText(/designation/i), 'Software Engineer')

    const submitButton = screen.getByRole('button', { name: /register/i })
    await user.click(submitButton)

    await waitFor(() => {
      expect(api.register).toHaveBeenCalledWith({
        name: 'John Doe',
        email: 'john@example.com',
        designation: 'Software Engineer',
      })
    })
  })

  it('should display error message on registration failure', async () => {
    const user = userEvent.setup()
    ;(api.register as any).mockRejectedValue(new Error('Email already registered'))

    await act(async () => {
      render(<RegistrationForm />)
    })

    await user.type(screen.getByLabelText(/name/i), 'John Doe')
    await user.type(screen.getByLabelText(/email/i), 'john@example.com')
    await user.selectOptions(screen.getByLabelText(/designation/i), 'Software Engineer')

    const submitButton = screen.getByRole('button', { name: /register/i })
    await user.click(submitButton)

    await waitFor(() => {
      expect(screen.getByText(/email already registered/i)).toBeInTheDocument()
    })
  })

  it('should show success message after successful registration', async () => {
    const user = userEvent.setup()
    ;(api.register as any).mockResolvedValue({
      id: '1',
      name: 'John Doe',
      email: 'john@example.com',
      designation: 'Engineer',
      registeredAt: '2024-01-01T00:00:00Z',
    })

    await act(async () => {
      render(<RegistrationForm />)
    })

    await user.type(screen.getByLabelText(/name/i), 'John Doe')
    await user.type(screen.getByLabelText(/email/i), 'john@example.com')
    await user.selectOptions(screen.getByLabelText(/designation/i), 'Software Engineer')

    const submitButton = screen.getByRole('button', { name: /register/i })
    await user.click(submitButton)

    await waitFor(() => {
      expect(screen.getByText(/registration successful/i)).toBeInTheDocument()
    })
  })

  it('should disable submit button while loading', async () => {
    const user = userEvent.setup()
    let resolveRegister: (value: any) => void
    const registerPromise = new Promise((resolve) => {
      resolveRegister = resolve
    })
    ;(api.register as any).mockReturnValue(registerPromise)

    await act(async () => {
      render(<RegistrationForm />)
    })

    await user.type(screen.getByLabelText(/name/i), 'John Doe')
    await user.type(screen.getByLabelText(/email/i), 'john@example.com')
    await user.selectOptions(screen.getByLabelText(/designation/i), 'Software Engineer')

    const submitButton = screen.getByRole('button', { name: /register/i })
    await user.click(submitButton)

    expect(screen.getByRole('button', { name: /registering/i })).toBeDisabled()

    resolveRegister!({
      id: '1',
      name: 'John Doe',
      email: 'john@example.com',
      designation: 'Engineer',
      registeredAt: '2024-01-01T00:00:00Z',
    })
  })
})

