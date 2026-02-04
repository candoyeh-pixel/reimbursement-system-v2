<!-- Add dummy Clock icon if not imported correctly -->
<script context="module">
    import { Clock } from "lucide-svelte";
</script>

<script lang="ts">
    import {
        FileText,
        CheckCircle2,
        XCircle,
        Wallet,
        Plus,
        ArrowRight,
        FilePlus2,
        Users,
        Settings,
    } from "lucide-svelte";

    let { data } = $props();
    const user = data.user;
    const stats = data.stats;

    async function logout() {
        await fetch("http://localhost:3001/api/auth/logout", {
            method: "POST",
        });
        window.location.href = "/login";
    }

    const statCards = [
        {
            label: "我的草稿",
            value: stats.drafts,
            icon: FileText,
            color: "text-[#657b83]",
            bg: "bg-[#eee8d5]/30",
            link: "/claims?status=draft",
        },
        {
            label: "待審核中",
            value: stats.pending,
            icon: Clock,
            color: "text-[#b58900]",
            bg: "bg-[#b58900]/10",
            link: "/claims?status=pending",
        },
        {
            label: "已核可",
            value: stats.approved,
            icon: CheckCircle2,
            color: "text-[#859900]",
            bg: "bg-[#859900]/10",
            link: "/claims?status=approved",
        },
        {
            label: "被駁回",
            value: stats.rejected,
            icon: XCircle,
            color: "text-[#dc322f]",
            bg: "bg-[#dc322f]/10",
            link: "/claims?status=rejected",
        },
    ];
</script>

<div class="p-8 space-y-8">
    <header class="flex items-center justify-between">
        <div>
            <h1 class="text-3xl font-bold text-[#586e75]">請款系統</h1>
            <p class="text-[#93a1a1] mt-1">
                你好, <span class="text-[#586e75] font-semibold"
                    >{user?.name}</span
                >，歡迎回來
            </p>
        </div>
        <div class="flex items-center space-x-4">
            <button
                onclick={logout}
                class="px-4 py-2 text-sm font-medium text-[#dc322f] hover:bg-[#dc322f]/10 rounded-lg transition-colors"
            >
                登出
            </button>
        </div>
    </header>

    <!-- Stats Grid -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        {#each statCards as stat}
            <a
                href={stat.link}
                class="p-6 bg-white border border-[#eee8d5] rounded-2xl shadow-sm hover:border-[#268bd2] hover:shadow-md transition-all group"
            >
                <div class="flex items-center justify-between mb-4">
                    <div class="p-2 {stat.bg} {stat.color} rounded-lg">
                        <stat.icon size={24} />
                    </div>
                </div>
                <p class="text-sm font-medium text-[#93a1a1]">{stat.label}</p>
                <p class="text-2xl font-bold text-[#586e75] mt-1">
                    {stat.value}
                </p>
            </a>
        {/each}
    </div>

    <!-- Quick Actions -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2 space-y-6">
            <h2 class="text-xl font-bold text-[#586e75]">快速動作</h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <a
                    href="/claims/new"
                    class="p-6 bg-[#268bd2] text-white rounded-2xl shadow-lg hover:bg-[#2aa198] transition-all flex items-center justify-between group"
                >
                    <div>
                        <h3 class="text-lg font-bold">建立請款單</h3>
                        <p class="text-white/80 text-sm mt-1">
                            新增一般報支或勞務報酬
                        </p>
                    </div>
                    <div
                        class="p-3 bg-white/20 rounded-xl group-hover:scale-110 transition-transform"
                    >
                        <FilePlus2 size={24} />
                    </div>
                </a>

                <a
                    href="/claims"
                    class="p-6 bg-white border border-[#eee8d5] rounded-2xl shadow-sm hover:border-[#268bd2] transition-all flex items-center justify-between group"
                >
                    <div>
                        <h3 class="text-lg font-bold text-[#586e75]">
                            查看所有請款
                        </h3>
                        <p class="text-[#93a1a1] text-sm mt-1">
                            追蹤申請進度與歷史記錄
                        </p>
                    </div>
                    <div
                        class="p-3 bg-[#eee8d5]/50 text-[#268bd2] rounded-xl group-hover:scale-110 transition-transform"
                    >
                        <ArrowRight size={24} />
                    </div>
                </a>
            </div>
        </div>

        <div class="space-y-6">
            <h2 class="text-xl font-bold text-[#586e75]">系統管理</h2>
            <div class="space-y-3">
                {#if user?.roleName === "admin" || user?.roleName === "財務"}
                    <a
                        href="/vendors"
                        class="w-full p-4 flex items-center space-x-4 bg-white border border-[#eee8d5] rounded-xl hover:bg-[#fdf6e3]/30 transition-colors"
                    >
                        <div
                            class="p-2 bg-[#eee8d5]/50 text-[#268bd2] rounded-lg"
                        >
                            <Users size={20} />
                        </div>
                        <span class="font-medium text-[#586e75]"
                            >供應商管理</span
                        >
                    </a>
                {/if}
                <a
                    href="/profile"
                    class="w-full p-4 flex items-center space-x-4 bg-white border border-[#eee8d5] rounded-xl hover:bg-[#fdf6e3]/30 transition-colors"
                >
                    <div class="p-2 bg-[#eee8d5]/50 text-[#268bd2] rounded-lg">
                        <Settings size={20} />
                    </div>
                    <span class="font-medium text-[#586e75]">個人中心</span>
                </a>
            </div>
        </div>
    </div>

    <!-- Summary Section -->
    <div
        class="p-8 bg-[#eee8d5]/30 rounded-3xl flex flex-col items-center justify-center text-center space-y-4"
    >
        <div class="p-4 bg-white rounded-full shadow-sm text-[#268bd2]">
            <Wallet size={32} />
        </div>
        <div>
            <h3 class="text-sm font-medium text-[#93a1a1]">今年累計請款金額</h3>
            <p class="text-4xl font-bold text-[#586e75] mt-1">
                ${stats.totalAmount.toLocaleString()}
            </p>
        </div>
    </div>
</div>
