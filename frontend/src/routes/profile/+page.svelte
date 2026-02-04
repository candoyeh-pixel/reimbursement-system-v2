<script lang="ts">
    import { User, Mail, Shield, Home } from "lucide-svelte";
    let { data } = $props();
    const user = data.user;
</script>

<div class="p-8 max-w-4xl mx-auto">
    <div class="flex items-center space-x-4 mb-8">
        <a
            href="/"
            class="p-2 text-[#93a1a1] hover:text-[#586e75] hover:bg-[#eee8d5] rounded-lg transition-colors"
        >
            <Home size={24} />
        </a>
        <h1 class="text-3xl font-bold text-[#586e75]">個人中心</h1>
    </div>

    <div
        class="bg-white border border-[#eee8d5] rounded-2xl shadow-sm overflow-hidden"
    >
        <div
            class="p-8 bg-[#fdf6e3]/30 border-b border-[#eee8d5] flex items-center space-x-6"
        >
            <div
                class="w-24 h-24 bg-[#268bd2] text-white rounded-full flex items-center justify-center text-4xl font-bold"
            >
                {user?.name?.[0] || "?"}
            </div>
            <div>
                <h2 class="text-2xl font-bold text-[#586e75]">{user?.name}</h2>
                <p class="text-[#93a1a1]">{user?.roleName} 使用者</p>
            </div>
        </div>

        <div class="p-8 space-y-6">
            <div class="flex items-center space-x-4">
                <div class="p-3 bg-[#eee8d5]/50 text-[#657b83] rounded-xl">
                    <User size={20} />
                </div>
                <div>
                    <p class="text-sm text-[#93a1a1]">使用者 ID</p>
                    <p class="font-medium text-[#586e75]">{user?.id}</p>
                </div>
            </div>

            <div class="flex items-center space-x-4">
                <div class="p-3 bg-[#eee8d5]/50 text-[#657b83] rounded-xl">
                    <Mail size={20} />
                </div>
                <div>
                    <p class="text-sm text-[#93a1a1]">電子郵件</p>
                    <p class="font-medium text-[#586e75]">{user?.email}</p>
                </div>
            </div>

            <div class="flex items-center space-x-4">
                <div class="p-3 bg-[#eee8d5]/50 text-[#657b83] rounded-xl">
                    <Shield size={20} />
                </div>
                <div>
                    <p class="text-sm text-[#93a1a1]">系統權限</p>
                    <div class="flex flex-wrap gap-2 mt-1">
                        {#each (user?.permissions || "").split(",") as permission}
                            <span
                                class="px-2 py-1 bg-[#268bd2]/10 text-[#268bd2] text-xs font-semibold rounded-md"
                            >
                                {permission.trim()}
                            </span>
                        {/each}
                    </div>
                </div>
            </div>
        </div>
    </div>
</div>
