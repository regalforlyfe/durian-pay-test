export interface LoginResponse {
  token: string
  role: string
  email: string
}

export async function login(email: string, password: string): Promise<LoginResponse> {
  const res = await fetch('/dashboard/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  })

  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }))
    throw new Error(err?.message || 'Login failed')
  }

  const data = await res.json()
  console.log(data);
  
  return { token: data.token, role: data.role, email: data.email }
}
