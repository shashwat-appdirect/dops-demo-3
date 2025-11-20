import { describe, it, expect, vi, beforeEach } from 'vitest'
import { api } from './api'

// Mock fetch globally
;(globalThis as any).fetch = vi.fn()

describe('API Service', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getAttendeeCount', () => {
    it('should fetch attendee count successfully', async () => {
      const mockCount = { count: 42 }
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockCount,
      })

      const result = await api.getAttendeeCount()
      expect(result).toEqual(mockCount)
      expect(globalThis.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/attendees/count'),
        expect.objectContaining({
          credentials: 'include',
          headers: expect.objectContaining({
            'Content-Type': 'application/json',
          }),
        })
      )
    })

    it('should handle fetch errors', async () => {
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: false,
        json: async () => ({ error: 'Server error' }),
      })

      await expect(api.getAttendeeCount()).rejects.toThrow()
    })
  })

  describe('register', () => {
    it('should register an attendee successfully', async () => {
      const mockAttendee = {
        id: '123',
        name: 'John Doe',
        email: 'john@example.com',
        designation: 'Engineer',
        registeredAt: '2024-01-01T00:00:00Z',
      }
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockAttendee,
      })

      const result = await api.register({
        name: 'John Doe',
        email: 'john@example.com',
        designation: 'Engineer',
      })

      expect(result).toEqual(mockAttendee)
      expect(globalThis.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/register'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({
            name: 'John Doe',
            email: 'john@example.com',
            designation: 'Engineer',
          }),
        })
      )
    })

    it('should handle registration errors', async () => {
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: false,
        json: async () => ({ error: 'Email already registered' }),
      })

      await expect(
        api.register({
          name: 'John Doe',
          email: 'john@example.com',
          designation: 'Engineer',
        })
      ).rejects.toThrow('Email already registered')
    })
  })

  describe('adminLogin', () => {
    it('should login successfully', async () => {
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => ({ message: 'Login successful' }),
      })

      const result = await api.adminLogin('password123')
      expect(result.message).toBe('Login successful')
      expect(globalThis.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/api/admin/login'),
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({ password: 'password123' }),
        })
      )
    })
  })

  describe('adminLogout', () => {
    it('should logout successfully', async () => {
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => ({ message: 'Logged out successfully' }),
      })

      const result = await api.adminLogout()
      expect(result.message).toBe('Logged out successfully')
    })
  })

  describe('getSpeakers', () => {
    it('should fetch speakers and normalize linkedInUrl', async () => {
      const mockSpeakers = [
        {
          id: '1',
          name: 'Speaker 1',
          bio: 'Bio',
          imageUrl: 'image.jpg',
          linkedInUrl: 'linkedin.com/speaker1',
        },
      ]
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockSpeakers,
      })

      const result = await api.getSpeakers()
      expect(result[0].linkedIn).toBe('linkedin.com/speaker1')
    })
  })

  describe('createSpeaker', () => {
    it('should create a speaker successfully', async () => {
      const mockSpeaker = {
        id: '1',
        name: 'Speaker 1',
        bio: 'Bio',
        imageUrl: 'image.jpg',
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z',
      }
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockSpeaker,
      })

      const result = await api.createSpeaker({
        name: 'Speaker 1',
        bio: 'Bio',
        imageUrl: 'image.jpg',
      })

      expect(result).toEqual(mockSpeaker)
    })
  })

  describe('createSession', () => {
    it('should create a session successfully', async () => {
      const mockSession = {
        id: '1',
        title: 'Session 1',
        description: 'Description',
        time: '10:00 AM',
        speakerId: '1',
        createdAt: '2024-01-01T00:00:00Z',
        updatedAt: '2024-01-01T00:00:00Z',
      }
      ;(globalThis.fetch as any).mockResolvedValueOnce({
        ok: true,
        json: async () => mockSession,
      })

      const result = await api.createSession({
        title: 'Session 1',
        description: 'Description',
        time: '10:00 AM',
        speakerId: '1',
      })

      expect(result).toEqual(mockSession)
    })
  })
})

