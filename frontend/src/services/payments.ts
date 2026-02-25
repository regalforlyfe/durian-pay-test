export interface Payment {
  id: string
  merchant: string
  amount: string
  created_at: string
  status: 'completed' | 'processing' | 'failed'
}

export async function fetchPayments(status?: string): Promise<Payment[]> {
  const token = localStorage.getItem('token')
  const url = new URL('/dashboard/v1/payments', window.location.origin)
  if (status) url.searchParams.set('status', status)

  const res = await fetch(url.toString(), {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
    },
  })

  if (!res.ok) {
    throw new Error('Failed to fetch payments')
  }

  const data: { payments: Payment[] } = await res.json()
  return data.payments ?? []
}
