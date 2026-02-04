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
        Upload,
        CreditCard,
        AlertCircle,
        Trash2,
    } from "lucide-svelte";
    import { page } from "$app/stores";

    let { data } = $props();
    let claim = $derived(data.claim);
    let user = $derived(data.user);
    let jwt = $derived(data.jwt);
    let loading = $state(false);
    let error = $state("");
    let note = $state("");
    let evidenceFile = $state<string | null>(null);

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
            case "pending_manager":
            case "pending_approval":
                return "bg-blue-100 text-blue-600";
            case "pending_finance":
                return "bg-indigo-100 text-indigo-600";
            case "pending_payment":
                return "bg-yellow-100 text-yellow-600";
            case "pending_receipt":
                return "bg-orange-100 text-orange-600";
            case "pending_finance_review":
                return "bg-purple-100 text-purple-600";
            case "completed":
                return "bg-green-100 text-green-600";
            case "rejected":
                return "bg-red-100 text-red-600";
            default:
                return "bg-gray-100 text-gray-400";
        }
    }

    function getStatusLabel(status: string) {
        switch (status) {
            case "draft":
                return "草稿";
            case "pending_manager":
            case "pending_approval":
                return "待主管審核";
            case "pending_finance":
                return "待財務審核";
            case "pending_payment":
                return "待付款";
            case "pending_receipt":
                return "待補收據";
            case "pending_finance_review":
                return "待財務複核";
            case "completed":
                return "已完成";
            case "rejected":
                return "已退回";
            default:
                return status || "未知";
        }
    }

    async function handleStatusUpdate(newStatus: string, actionLabel: string) {
        if (!confirm(`確定要${actionLabel}此申請嗎？`)) return;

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

    async function handleDeleteClaim() {
        if (!confirm("確定要永久刪除此請款單嗎？此動作無法復原。")) return;

        loading = true;
        try {
            const res = await fetch(
                `http://localhost:3001/api/claims/${claim.id}`,
                {
                    method: "DELETE",
                    headers: {
                        Authorization: `Bearer ${jwt}`,
                    },
                },
            );

            if (res.ok) {
                window.location.href = "/claims";
            } else {
                const result = await res.json();
                alert(result.error || "刪除失敗");
            }
        } catch (err) {
            alert("連線錯誤");
        } finally {
            loading = false;
        }
    }

    // Permission and Action visibility
    const isManager = user?.roleName === "admin" || user?.roleName === "主管";
    const isFinance =
        user?.roleName === "admin" ||
        user?.roleName === "財務" ||
        user?.roleName === "finance";
    const isOwner = user?.id === claim?.applicantId;

    const canManagerAction =
        isManager &&
        (claim?.status === "pending_manager" ||
            claim?.status === "pending_approval");
    const canFinanceAction = isFinance && claim?.status === "pending_finance";
    const canPaymentAction = isFinance && claim?.status === "pending_payment";
    const canFinanceReviewAction =
        isFinance && claim?.status === "pending_finance_review";
    const canApplicantEvidenceAction =
        isOwner && claim?.status === "pending_receipt";

    const canDelete =
        (isOwner || user?.roleName === "admin") &&
        (claim?.status === "draft" || claim?.status === "rejected");
</script>

<div class="min-h-screen bg-[#fdf6e3] overflow-x-auto">
    <div class="max-w-[1100px] min-w-[1100px] mx-auto p-6">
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
                                {getStatusLabel(claim.status)}
                            </span>
                            <span class="text-sm text-[#93a1a1]"
                                >單號: {claim.id}</span
                            >
                        </div>
                        <h1 class="text-3xl font-bold text-[#586e75]">
                            {claim.description || "無案由"}
                        </h1>
                    </div>

                    <div class="flex space-x-3">
                        {#if canManagerAction}
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate("rejected", "駁回")}
                                class="px-4 py-2 border border-[#dc322f] text-[#dc322f] rounded-lg hover:bg-[#dc322f] hover:text-white transition-colors flex items-center"
                            >
                                <XCircle size={18} class="mr-2" /> 駁回
                            </button>
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate(
                                        "pending_finance",
                                        "核准送財務",
                                    )}
                                class="px-6 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm flex items-center"
                            >
                                <CheckCircle size={18} class="mr-2" /> 核准
                            </button>
                        {/if}

                        {#if canFinanceAction}
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate("rejected", "退回主管")}
                                class="px-4 py-2 border border-[#dc322f] text-[#dc322f] rounded-lg hover:bg-[#dc322f] hover:text-white transition-colors flex items-center"
                            >
                                <XCircle size={18} class="mr-2" /> 退回
                            </button>
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate(
                                        "pending_payment",
                                        "核准待付款",
                                    )}
                                class="px-6 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm flex items-center"
                            >
                                <CheckCircle size={18} class="mr-2" /> 財務核准
                            </button>
                        {/if}

                        {#if canPaymentAction}
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate(
                                        "completed",
                                        "標記為已付款",
                                    )}
                                class="px-6 py-2 bg-[#859900] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm flex items-center"
                            >
                                <CreditCard size={18} class="mr-2" /> 標記已付款
                            </button>
                        {/if}

                        {#if canFinanceReviewAction}
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate(
                                        "rejected",
                                        "憑證不符退回",
                                    )}
                                class="px-4 py-2 border border-[#dc322f] text-[#dc322f] rounded-lg hover:bg-[#dc322f] hover:text-white transition-colors flex items-center"
                            >
                                <XCircle size={18} class="mr-2" /> 憑證退回
                            </button>
                            <button
                                disabled={loading}
                                onclick={() =>
                                    handleStatusUpdate("completed", "核准結案")}
                                class="px-6 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm flex items-center"
                            >
                                <CheckCircle size={18} class="mr-2" /> 核准結案
                            </button>
                        {/if}

                        {#if canDelete}
                            <button
                                disabled={loading}
                                onclick={handleDeleteClaim}
                                class="px-4 py-2 border border-red-500 text-red-500 rounded-lg hover:bg-red-500 hover:text-white transition-colors flex items-center"
                            >
                                <Trash2 size={18} class="mr-2" />
                                刪除單據
                            </button>
                        {/if}
                    </div>
                </div>

                {#if claim.status === "pending_receipt" && isOwner}
                    <div
                        class="mt-6 p-6 bg-orange-50 border border-orange-200 rounded-2xl flex items-center justify-between"
                    >
                        <div class="flex items-center space-x-4">
                            <div
                                class="p-3 bg-orange-100 text-orange-600 rounded-full"
                            >
                                <AlertCircle size={24} />
                            </div>
                            <div>
                                <h3 class="font-bold text-orange-800">
                                    付款已完成，但缺少正本憑證
                                </h3>
                                <p class="text-orange-700 text-sm">
                                    請補傳發票或收據影像以完成簽核結案流程。
                                </p>
                            </div>
                        </div>
                        <button
                            onclick={() =>
                                handleStatusUpdate(
                                    "pending_finance_review",
                                    "提交憑證",
                                )}
                            class="px-6 py-2 bg-orange-600 text-white rounded-lg hover:bg-orange-700 transition-colors flex items-center shadow-sm"
                        >
                            <Upload size={18} class="mr-2" /> 補傳憑證
                        </button>
                    </div>
                {/if}

                <div class="grid grid-cols-1 lg:grid-cols-3 gap-8 mt-8">
                    <!-- Main Content -->
                    <div class="lg:col-span-2 space-y-6">
                        <!-- Status Note Input if needed -->
                        {#if canManagerAction || canFinanceAction || canPaymentAction || canFinanceReviewAction}
                            <div
                                class="bg-white p-4 border border-[#eee8d5] rounded-xl shadow-sm"
                            >
                                <label
                                    for="audit-note"
                                    class="block text-sm font-medium text-[#657b83] mb-2"
                                    >審核備註</label
                                >
                                <textarea
                                    id="audit-note"
                                    bind:value={note}
                                    placeholder="請輸入審核意見或付款註記..."
                                    class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                                    rows="2"
                                ></textarea>
                            </div>
                        {/if}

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
                                    <span
                                        class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                        >受款人</span
                                    >
                                    <p
                                        class="text-[#657b83] font-medium text-lg"
                                    >
                                        {claim.payee}
                                    </p>
                                </div>
                                <div>
                                    <span
                                        class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                        >申請金額</span
                                    >
                                    <p class="text-[#268bd2] font-bold text-lg">
                                        ${claim.amount.toLocaleString()}
                                    </p>
                                </div>
                                <div>
                                    <span
                                        class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                        >申請日期</span
                                    >
                                    <p class="text-[#657b83]">
                                        {formatDate(claim.date)}
                                    </p>
                                </div>
                                <div>
                                    <span
                                        class="block text-xs font-semibold text-[#93a1a1] uppercase tracking-wider mb-1"
                                        >類型</span
                                    >
                                    <p class="text-[#657b83]">
                                        {claim.type === "employee"
                                            ? "員工報銷"
                                            : claim.type === "vendor"
                                              ? "廠商請款"
                                              : claim.type === "service"
                                                ? "個人勞務"
                                                : "一般報支"}
                                    </p>
                                </div>
                            </div>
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
                                    <thead
                                        class="bg-[#fdf6e3]/50 text-[#586e75]"
                                    >
                                        <tr>
                                            <th class="px-4 py-2 rounded-l-lg"
                                                >項目說明</th
                                            >
                                            <th class="px-4 py-2">類別</th>
                                            <th class="px-4 py-2">發票/憑證</th>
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
                                                <td
                                                    class="px-4 py-3 text-[#93a1a1]"
                                                    >{item.category || "-"}</td
                                                >
                                                <td class="px-4 py-3">
                                                    {#if item.noReceipt}
                                                        <span
                                                            class="text-xs text-orange-500 bg-orange-50 px-2 py-0.5 rounded"
                                                            >無收據</span
                                                        >
                                                    {:else if item.fileUrl}
                                                        <a
                                                            href={item.fileUrl}
                                                            target="_blank"
                                                            class="text-[#268bd2] hover:underline flex items-center"
                                                        >
                                                            <FileText
                                                                size={14}
                                                                class="mr-1"
                                                            /> 查看
                                                        </a>
                                                    {:else}
                                                        <span
                                                            class="text-xs text-red-400"
                                                            >未上傳</span
                                                        >
                                                    {/if}
                                                </td>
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
                            <div class="space-y-4">
                                {#each claim.history || [] as event}
                                    <div class="flex space-x-3">
                                        <div class="flex flex-col items-center">
                                            <div
                                                class="w-2 h-2 rounded-full bg-[#268bd2] mt-2"
                                            ></div>
                                            <div
                                                class="w-px h-full bg-gray-200"
                                            ></div>
                                        </div>
                                        <div class="pb-4">
                                            <p class="text-xs text-[#93a1a1]">
                                                {formatDate(event.timestamp)}
                                            </p>
                                            <p
                                                class="text-sm font-bold text-[#586e75]"
                                            >
                                                {getStatusLabel(event.action)}
                                            </p>
                                            <p class="text-xs text-[#657b83]">
                                                {event.actorName}
                                            </p>
                                            {#if event.note}
                                                <p
                                                    class="mt-1 p-2 bg-gray-50 rounded text-xs text-gray-600 italic"
                                                >
                                                    "{event.note}"
                                                </p>
                                            {/if}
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
</div>
