<script lang="ts">
    import {
        ArrowLeft,
        CheckCircle,
        XCircle,
        Clock,
        FileText,
        DollarSign,
        User,
        Building2,
        Calendar,
    } from "lucide-svelte";
    import { page } from "$app/stores";

    let { data } = $props();
    const { claim, user, jwt } = data;
    let loading = $state(false);
    let error = $state("");

    function formatDate(dateStr: string) {
        if (!dateStr) return "-";
        return new Date(dateStr).toLocaleDateString("zh-TW", {
            year: "numeric",
            month: "long",
            day: "numeric",
            hour: "2-digit",
            minute: "2-digit",
        });
    }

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

    async function handleStatusUpdate(newStatus: string, note: string = "") {
        if (
            !confirm(
                `確定要${newStatus === "approved" ? "核准" : "駁回"}此申請嗎？`,
            )
        )
            return;

        loading = true;
        try {
            const res = await fetch(
                `http://localhost:3001/api/claims/${claim.id}/status`,
                {
                    method: "PATCH",
                    headers: {
                        "Content-Type": "application/json",
                        Authorization: `Bearer ${jwt}`,
                    },
                    body: JSON.stringify({ status: newStatus, note }),
                },
            );

            if (res.ok) {
                window.location.reload();
            } else {
                const result = await res.json();
                alert(result.error || "操作失敗");
            }
        } catch (err) {
            alert("連線錯誤");
        } finally {
            loading = false;
        }
    }

    // Permission check
    const isApprover = user?.roleName === "admin" || user?.roleName === "主管"; // Simplified role check
    const isOwner = user?.id === claim?.applicantId;
    const canApprove = isApprover && claim?.status === "pending_approval";
    const canReject = isApprover && claim?.status === "pending_approval";
</script>

<div class="p-8 max-w-5xl mx-auto">
    <div class="mb-8">
        <a
            href="/claims"
            class="text-[#93a1a1] hover:text-[#586e75] flex items-center space-x-2 mb-4 transition-colors"
        >
            <ArrowLeft size={20} />
            <span>返回列表</span>
        </a>

        {#if !claim}
            <div
                class="p-12 text-center bg-white rounded-2xl border border-[#eee8d5]"
            >
                <p class="text-[#dc322f]">無法讀取請款單，請稍後再試。</p>
            </div>
        {:else}
            <div class="flex items-start justify-between">
                <div>
                    <div class="flex items-center space-x-3 mb-2">
                        <span
                            class="px-3 py-1 rounded-full text-sm font-semibold {getStatusBadgeClass(
                                claim.status,
                            )}"
                        >
                            {claim.status}
                        </span>
                        <span class="text-sm text-[#93a1a1]"
                            >單號: {claim.id}</span
                        >
                    </div>
                    <h1 class="text-3xl font-bold text-[#586e75]">
                        {claim.description || "無案由"}
                    </h1>
                </div>

                {#if canApprove}
                    <div class="flex space-x-3">
                        <button
                            disabled={loading}
                            onclick={() => handleStatusUpdate("rejected")}
                            class="px-4 py-2 border border-[#dc322f] text-[#dc322f] rounded-lg hover:bg-[#dc322f] hover:text-white transition-colors disabled:opacity-50 flex items-center"
                        >
                            <XCircle size={18} class="mr-2" />
                            駁回
                        </button>
                        <button
                            disabled={loading}
                            onclick={() => handleStatusUpdate("approved")}
                            class="px-6 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm disabled:opacity-50 flex items-center"
                        >
                            <CheckCircle size={18} class="mr-2" />
                            核准
                        </button>
                    </div>
                {/if}
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-3 gap-8 mt-8">
                <!-- Main Content -->
                <div class="lg:col-span-2 space-y-6">
                    <!-- Details Card -->
                    <div
                        class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                    >
                        <h2
                            class="text-lg font-semibold text-[#586e75] mb-6 border-b border-[#eee8d5] pb-2 flex items-center"
                        >
                            <FileText size={20} class="mr-2" />
                            申請內容
                        </h2>

                        <div class="grid grid-cols-2 gap-6">
                            <div>
                                <label
                                    class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                    >受款人</label
                                >
                                <p class="text-[#657b83] font-medium text-lg">
                                    {claim.payee}
                                </p>
                            </div>
                            <div>
                                <label
                                    class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                    >申請金額</label
                                >
                                <p class="text-[#268bd2] font-bold text-lg">
                                    ${claim.amount.toLocaleString()}
                                </p>
                            </div>
                            <div>
                                <label
                                    class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                    >申請日期</label
                                >
                                <p class="text-[#657b83]">
                                    {formatDate(claim.date)}
                                </p>
                            </div>
                            <div>
                                <label
                                    class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                    >類型</label
                                >
                                <p class="text-[#657b83]">
                                    {claim.type === "general"
                                        ? "一般報支"
                                        : "勞務報酬"}
                                </p>
                            </div>
                        </div>

                        {#if claim.vendor}
                            <div
                                class="mt-6 p-4 bg-[#fdf6e3]/30 rounded-xl border border-[#eee8d5]"
                            >
                                <h3
                                    class="text-sm font-semibold text-[#586e75] mb-2 flex items-center"
                                >
                                    <Building2 size={16} class="mr-2" />
                                    供應商資訊
                                </h3>
                                <p class="text-[#657b83] text-sm">
                                    <span class="text-[#93a1a1]">名稱:</span>
                                    {claim.vendor.name}
                                </p>
                                <p class="text-[#657b83] text-sm">
                                    <span class="text-[#93a1a1]">統編:</span>
                                    {claim.vendor.taxId || "-"}
                                </p>
                            </div>
                        {/if}
                    </div>

                    <!-- Line Items -->
                    <div
                        class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                    >
                        <h2
                            class="text-lg font-semibold text-[#586e75] mb-6 border-b border-[#eee8d5] pb-2 flex items-center"
                        >
                            <DollarSign size={20} class="mr-2" />
                            費用明細
                        </h2>
                        <div class="overflow-x-auto">
                            <table class="w-full text-left text-sm">
                                <thead class="bg-[#fdf6e3]/50 text-[#586e75]">
                                    <tr>
                                        <th class="px-4 py-2 rounded-l-lg"
                                            >項目說明</th
                                        >
                                        <th class="px-4 py-2">類別</th>
                                        <th
                                            class="px-4 py-2 text-right rounded-r-lg"
                                            >金額</th
                                        >
                                    </tr>
                                </thead>
                                <tbody class="divide-y divide-[#eee8d5]">
                                    {#each claim.lineItems || [] as item}
                                        <tr>
                                            <td
                                                class="px-4 py-3 font-medium text-[#657b83]"
                                                >{item.description}</td
                                            >
                                            <td class="px-4 py-3 text-[#93a1a1]"
                                                >{item.category}</td
                                            >
                                            <td
                                                class="px-4 py-3 text-right font-bold text-[#657b83]"
                                                >${item.amount.toLocaleString()}</td
                                            >
                                        </tr>
                                    {/each}
                                </tbody>
                            </table>
                        </div>
                    </div>
                </div>

                <!-- Sidebar -->
                <div class="space-y-6">
                    <!-- Applicant Info -->
                    <div
                        class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                    >
                        <h2
                            class="text-lg font-semibold text-[#586e75] mb-4 border-b border-[#eee8d5] pb-2 flex items-center"
                        >
                            <User size={20} class="mr-2" />
                            申請人
                        </h2>
                        <div class="flex items-center space-x-3">
                            <div
                                class="w-10 h-10 rounded-full bg-[#eee8d5] flex items-center justify-center text-[#586e75] font-bold"
                            >
                                {claim.applicant?.name?.charAt(0) || "U"}
                            </div>
                            <div>
                                <p class="text-[#657b83] font-medium">
                                    {claim.applicant?.name}
                                </p>
                                <p class="text-[#93a1a1] text-xs">
                                    {claim.applicant?.email}
                                </p>
                            </div>
                        </div>
                    </div>

                    <!-- History Timeline -->
                    <div
                        class="bg-white p-6 border border-[#eee8d5] rounded-2xl shadow-sm"
                    >
                        <h2
                            class="text-lg font-semibold text-[#586e75] mb-4 border-b border-[#eee8d5] pb-2 flex items-center"
                        >
                            <Clock size={20} class="mr-2" />
                            簽核歷程
                        </h2>
                        <div
                            class="space-y-6 relative before:absolute before:inset-0 before:ml-2.5 before:-translate-x-px md:before:mx-auto md:before:translate-x-0 before:h-full before:w-0.5 before:bg-gradient-to-b before:from-transparent before:via-slate-300 before:to-transparent"
                        >
                            {#each claim.history || [] as event}
                                <div
                                    class="relative flex items-center justify-between md:justify-normal md:odd:flex-row-reverse group is-active"
                                >
                                    <div
                                        class="flex items-center justify-center w-5 h-5 rounded-full border border-white bg-[#efece1] group-[.is-active]:bg-[#268bd2] text-[#fdf6e3] shadow shrink-0 md:order-1 md:group-odd:-translate-x-1/2 md:group-even:translate-x-1/2 z-10"
                                    ></div>
                                    <div
                                        class="w-[calc(100%-4rem)] md:w-[calc(50%-2.5rem)] p-3 rounded-xl border border-[#eee8d5] bg-white shadow-sm"
                                    >
                                        <div
                                            class="flex items-center justify-between space-x-2 mb-1"
                                        >
                                            <div
                                                class="font-bold text-[#586e75] text-sm"
                                            >
                                                {event.action}
                                            </div>
                                            <time
                                                class="font-mono text-xs text-[#93a1a1]"
                                                >{formatDate(
                                                    event.timestamp,
                                                ).split(" ")[0]}</time
                                            >
                                        </div>
                                        <div class="text-[#657b83] text-xs">
                                            {event.actorName}
                                            {#if event.note}
                                                <span
                                                    class="block mt-1 p-2 bg-[#fdf6e3] rounded text-[#859900] italic"
                                                    >"{event.note}"</span
                                                >
                                            {/if}
                                        </div>
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>
                </div>
            </div>
        {/if}
    </div>
</div>
