<script lang="ts">
    import {
        Plus,
        Search,
        Building2,
        Mail,
        Phone,
        Globe,
        User,
    } from "lucide-svelte";
    let { data } = $props();
    const vendors = data.vendors;

    let showModal = $state(false);
    let name = $state("");
    let taxId = $state("");
    let contactPerson = $state("");
    let email = $state("");
    let phone = $state("");
    let website = $state("");
    let loading = $state(false);
    let error = $state("");

    async function handleAddVendor() {
        loading = true;
        error = "";
        try {
            const res = await fetch("http://localhost:3001/api/vendors", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    Authorization: `Bearer ${data.jwt}`,
                },
                body: JSON.stringify({
                    name,
                    taxId,
                    contactPerson,
                    email,
                    phone,
                    website,
                }),
            });

            if (res.ok) {
                window.location.reload();
            } else {
                const result = await res.json();
                error = result.error || "儲存失敗";
            }
        } catch (err) {
            error = "連線失敗";
        } finally {
            loading = false;
        }
    }
</script>

<div class="p-8">
    <div class="flex items-center justify-between mb-8">
        <div>
            <h1 class="text-3xl font-bold text-[#586e75]">供應商管理</h1>
            <p class="text-[#93a1a1] mt-1">管理廠商資料、聯繫資訊及統編</p>
        </div>
        <button
            onclick={() => (showModal = true)}
            class="flex items-center space-x-2 px-6 py-3 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-all shadow-sm"
        >
            <Plus size={20} />
            <span>新增供應商</span>
        </button>
    </div>

    <div
        class="bg-white border border-[#eee8d5] rounded-2xl shadow-sm overflow-hidden"
    >
        <div class="p-4 border-b border-[#eee8d5] bg-[#fdf6e3]/30">
            <div class="relative max-w-md">
                <Search
                    class="absolute left-3 top-1/2 -translate-y-1/2 text-[#93a1a1]"
                    size={18}
                />
                <input
                    type="text"
                    placeholder="搜尋廠商名稱或統編..."
                    class="w-full pl-10 pr-4 py-2 bg-white border border-[#eee8d5] rounded-lg focus:outline-none focus:ring-2 focus:ring-[#268bd2] transition-all text-sm"
                />
            </div>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 p-6">
            {#each vendors as vendor}
                <div
                    class="p-6 border border-[#eee8d5] rounded-xl hover:border-[#268bd2] hover:shadow-md transition-all group relative bg-white"
                >
                    <div class="flex items-start justify-between mb-4">
                        <div
                            class="p-3 bg-[#eee8d5]/50 rounded-lg text-[#268bd2]"
                        >
                            <Building2 size={24} />
                        </div>
                        <span
                            class="text-xs font-mono text-[#93a1a1] bg-[#fdf6e3] px-2 py-1 rounded"
                        >
                            {vendor.taxId || "無統編"}
                        </span>
                    </div>

                    <h3
                        class="text-lg font-bold text-[#586e75] mb-4 group-hover:text-[#268bd2] transition-colors"
                    >
                        {vendor.name}
                    </h3>

                    <div class="space-y-3">
                        <div class="flex items-center text-sm text-[#657b83]">
                            <User size={16} class="mr-3 text-[#93a1a1]" />
                            <span>{vendor.contactPerson || "未提供聯繫人"}</span
                            >
                        </div>
                        {#if vendor.email}
                            <div
                                class="flex items-center text-sm text-[#657b83]"
                            >
                                <Mail size={16} class="mr-3 text-[#93a1a1]" />
                                <span class="truncate">{vendor.email}</span>
                            </div>
                        {/if}
                        {#if vendor.phone}
                            <div
                                class="flex items-center text-sm text-[#657b83]"
                            >
                                <Phone size={16} class="mr-3 text-[#93a1a1]" />
                                <span>{vendor.phone}</span>
                            </div>
                        {/if}
                        {#if vendor.website}
                            <div
                                class="flex items-center text-sm text-[#657b83]"
                            >
                                <Globe size={16} class="mr-3 text-[#93a1a1]" />
                                <a
                                    href={vendor.website}
                                    target="_blank"
                                    class="truncate text-[#268bd2] hover:underline"
                                    >{vendor.website}</a
                                >
                            </div>
                        {/if}
                    </div>
                </div>
            {/each}

            {#if vendors.length === 0}
                <div class="col-span-full py-20 text-center text-[#93a1a1]">
                    <Building2 size={64} class="mx-auto mb-4 opacity-10" />
                    <p class="text-lg">目前尚無供應商資料</p>
                    <p class="text-sm mt-2">點擊右上角按鈕開始新增</p>
                </div>
            {/if}
        </div>
    </div>
</div>

{#if showModal}
    <div
        class="fixed inset-0 bg-[#002b36]/40 backdrop-blur-sm z-50 flex items-center justify-center p-4"
    >
        <div
            class="bg-white w-full max-w-lg rounded-2xl shadow-xl overflow-hidden animate-in fade-in zoom-in duration-200"
        >
            <div class="p-6 border-b border-[#eee8d5]">
                <h2 class="text-xl font-bold text-[#586e75]">新增供應商</h2>
            </div>

            <div class="p-6 space-y-4">
                <div class="grid grid-cols-2 gap-4">
                    <div class="col-span-2">
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >廠商全稱 *</label
                        >
                        <input
                            type="text"
                            bind:value={name}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                    <div>
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >統一編號</label
                        >
                        <input
                            type="text"
                            bind:value={taxId}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                    <div>
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >聯繫人</label
                        >
                        <input
                            type="text"
                            bind:value={contactPerson}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                    <div>
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >電子郵件</label
                        >
                        <input
                            type="email"
                            bind:value={email}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                    <div>
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >電話</label
                        >
                        <input
                            type="text"
                            bind:value={phone}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                    <div class="col-span-2">
                        <label
                            class="block text-sm font-medium text-[#657b83] mb-1"
                            >官網/連結</label
                        >
                        <input
                            type="url"
                            bind:value={website}
                            class="w-full px-4 py-2 border border-[#eee8d5] rounded-lg focus:ring-2 focus:ring-[#268bd2]"
                        />
                    </div>
                </div>

                {#if error}
                    <p class="text-sm text-[#dc322f]">{error}</p>
                {/if}
            </div>

            <div
                class="p-6 bg-[#fdf6e3]/30 border-t border-[#eee8d5] flex justify-end space-x-3"
            >
                <button
                    onclick={() => (showModal = false)}
                    class="px-4 py-2 text-[#657b83] hover:bg-white rounded-lg transition-colors"
                >
                    取消
                </button>
                <button
                    onclick={handleAddVendor}
                    disabled={loading || !name}
                    class="px-6 py-2 bg-[#268bd2] text-white rounded-lg hover:bg-[#2aa198] transition-colors shadow-sm disabled:opacity-50"
                >
                    {loading ? "儲存中..." : "儲存廠商"}
                </button>
            </div>
        </div>
    </div>
{/if}
