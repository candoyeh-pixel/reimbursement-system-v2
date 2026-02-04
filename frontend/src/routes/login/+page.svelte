<script lang="ts">
    let email = $state("");
    let password = $state("");
    let error = $state("");
    let loading = $state(false);

    async function handleSubmit(e: SubmitEvent) {
        e.preventDefault();
        loading = true;
        error = "";

        try {
            const res = await fetch("http://localhost:3001/api/auth/login", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ email, password }),
                credentials: "include",
            });

            if (res.ok) {
                // Login successful, redirect via server-side session or just reload
                window.location.href = "/";
            } else {
                const data = await res.json();
                error = data.error || "Login failed";
            }
        } catch (err) {
            error = "Connection error";
        } finally {
            loading = false;
        }
    }
</script>

<div class="flex items-center justify-center min-h-screen bg-[#fdf6e3]">
    <div class="w-full max-w-md p-8 bg-white rounded-lg shadow-md">
        <h1 class="mb-6 text-2xl font-bold text-center text-[#586e75]">
            請款系統
        </h1>

        <form onsubmit={handleSubmit} class="space-y-4">
            <div>
                <label
                    for="email"
                    class="block text-sm font-medium text-[#657b83]"
                    >Email</label
                >
                <input
                    type="email"
                    id="email"
                    bind:value={email}
                    required
                    class="w-full px-4 py-2 mt-1 border border-[#eee8d5] rounded-md focus:outline-none focus:ring-2 focus:ring-[#268bd2]"
                />
            </div>

            <div>
                <label
                    for="password"
                    class="block text-sm font-medium text-[#657b83]">密碼</label
                >
                <input
                    type="password"
                    id="password"
                    bind:value={password}
                    required
                    class="w-full px-4 py-2 mt-1 border border-[#eee8d5] rounded-md focus:outline-none focus:ring-2 focus:ring-[#268bd2]"
                />
            </div>

            {#if error}
                <p class="text-sm text-[#dc322f]">{error}</p>
            {/if}

            <button
                type="submit"
                disabled={loading}
                class="w-full py-2 text-white bg-[#268bd2] rounded-md hover:bg-[#2aa198] transition-colors disabled:opacity-50"
            >
                {loading ? "登入中..." : "登入"}
            </button>
        </form>
    </div>
</div>
