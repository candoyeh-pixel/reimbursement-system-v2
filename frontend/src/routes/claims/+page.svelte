<script lang="ts">
    import { Plus, Search, Filter, ChevronRight } from "lucide-svelte";
    let { data } = $props();
    const claims = data.claims;

    function getStatusBadgeClass(status: string) {
        switch (status) {
            case "draft":
                return "bg-gray-100 text-gray-600";
            case "pending_approval":
                return "bg-blue-100 text-blue-600";
            case "approved":
                return "bg-green-100 text-green-600";
            case "rejected":
                return "bg-red-100 text-red-600";
            default:
                return "bg-gray-100 text-gray-400";
        }
    }

    function formatDate(dateStr: string) {
        return new Date(dateStr).toLocaleDateString("zh-TW");
    }
</script>

<div class="p-8">
    <div class="flex items-center justify-between mb-8">
        <div>
            <h1 class="text-3xl font-bold text-[#586e75]">請款項管理</h1>
            <p class="text-[#93a1a1] mt-1">查看、搜尋及追蹤您的所有請款單</p>
        </div>
        <a
            href="/claims/new"
            class="flex items-center space-x-2 px-6 py-3 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-all shadow-sm"
        >
            <Plus size={20} />
            <span>建立請款單</span>
        </a>
    </div>

    <div
        class="bg-white border border-[#eee8d5] rounded-2xl shadow-sm overflow-hidden"
    >
        <div
            class="p-4 border-b border-[#eee8d5] flex items-center justify-between bg-[#fdf6e3]/30"
        >
            <div class="relative w-72">
                <Search
                    class="absolute left-3 top-1/2 -translate-y-1/2 text-[#93a1a1]"
                    size={18}
                />
                <input
                    type="text"
                    placeholder="搜尋受款人或案由..."
                    class="w-full pl-10 pr-4 py-2 bg-white border border-[#eee8d5] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#268bd2] transition-all text-sm"
                />
            </div>
            <button
                class="flex items-center space-x-2 px-4 py-2 text-[#657b83] hover:bg-white rounded-lg transition-colors border border-transparent hover:border-[#eee8d5]"
            >
                <Filter size={18} />
                <span class="text-sm">篩選條件</span>
            </button>
        </div>

        <div class="overflow-x-auto">
            <table class="w-full text-left border-collapse">
                <thead>
                    <tr
                        class="bg-[#fdf6e3]/50 text-[#586e75] text-sm uppercase tracking-wider"
                    >
                        <th class="px-6 py-4 font-semibold">日期</th>
                        <th class="px-6 py-4 font-semibold">類型</th>
                        <th class="px-6 py-4 font-semibold">受款人</th>
                        <th class="px-6 py-4 font-semibold">案由</th>
                        <th class="px-6 py-4 font-semibold">金額</th>
                        <th class="px-6 py-4 font-semibold">狀態</th>
                        <th class="px-6 py-4 font-semibold"></th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-[#eee8d5]">
                    {#each claims as claim}
                        <tr
                            class="hover:bg-[#fdf6e3]/20 transition-colors group"
                        >
                            <td class="px-6 py-4 text-sm text-[#657b83]">
                                {formatDate(claim.date)}
                            </td>
                            <td class="px-6 py-4 text-sm text-[#657b83]">
                                <span
                                    class="px-2 py-1 bg-[#eee8d5] rounded text-xs"
                                >
                                    {claim.type === "general"
                                        ? "一般報支"
                                        : "勞務報酬"}
                                </span>
                            </td>
                            <td
                                class="px-6 py-4 text-sm font-medium text-[#586e75]"
                            >
                                {claim.payee}
                            </td>
                            <td
                                class="px-6 py-4 text-sm text-[#93a1a1] max-w-xs truncate"
                            >
                                {claim.description}
                            </td>
                            <td
                                class="px-6 py-4 text-sm font-bold text-[#586e75]"
                            >
                                ${claim.amount.toLocaleString()}
                            </td>
                            <td class="px-6 py-4">
                                <span
                                    class="px-3 py-1 rounded-full text-xs font-semibold {getStatusBadgeClass(
                                        claim.status,
                                    )}"
                                >
                                    {claim.status}
                                </span>
                            </td>
                            <td class="px-6 py-4 text-right">
                                <a
                                    href="/claims/{claim.id}"
                                    class="text-[#268bd2] opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-end"
                                >
                                    <span class="text-xs mr-1">查看詳情</span>
                                    <ChevronRight size={16} />
                                </a>
                            </td>
                        </tr>
                    {/each}
                    {#if claims.length === 0}
                        <tr>
                            <td
                                colspan="7"
                                class="px-6 py-12 text-center text-[#93a1a1]"
                            >
                                <div class="flex flex-col items-center">
                                    <Search size={48} class="mb-4 opacity-20" />
                                    <p>尚無請款記錄</p>
                                </div>
                            </td>
                        </tr>
                    {/if}
                </tbody>
            </table>
        </div>
    </div>
</div>
