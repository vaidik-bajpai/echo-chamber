"use client"

import { useAuth } from "@clerk/nextjs"

export default function TestButton() {
  const { getToken } = useAuth()

  const callBackend = async () => {
    const token = await getToken()

    console.log("JWT:", token)

    const res = await fetch("http://localhost:7676/api/v1/protected", {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })

    const data = await res.json()
    console.log(data)
  }

  return <button onClick={callBackend}>Call Backend</button>
}