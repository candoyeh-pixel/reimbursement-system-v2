<script lang="ts">
    import { ArrowLeft } from "lucide-svelte";
    import EmployeeReimbursementForm from "$lib/components/EmployeeReimbursementForm.svelte";
    import VendorPaymentForm from "$lib/components/VendorPaymentForm.svelte";
    import ServicePaymentForm from "$lib/components/ServicePaymentForm.svelte";

    let { data } = $props();
    let user = $derived(data.user);
    let jwt = $derived(data.jwt);
    let vendors = $derived(data.vendors);

    let selectedType = $state<"employee" | "vendor" | "service">("employee");
    let loading = $state(false);
    let error = $state("");

    const tabs = [
        { id: "employee" as const, label: "員工報銷" },
        { id: "vendor" as const, label: "廠商請款" },
        { id: "service" as const, label: "個人勞務" },
    ];

    async function handleSubmit(status: string, formData: any) {
        loading = true;
        error = "";

        try {
            const res = await fetch("http://localhost:3001/api/claims", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    Authorization: `Bearer ${jwt}`,
                },
                body: JSON.stringify({
                    ...formData,
                    payee: formData.payee || user?.name || "",
                }),
            });

            if (res.ok) {
                window.location.href = "/claims";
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

<div class="min-h-screen bg-[#fdf6e3] overflow-x-auto">
    <div class="w-[1100px] mx-auto p-6">
        <!-- Back Button -->
        <a
            href="/claims"
            class="inline-flex items-center text-[#93a1a1] hover:text-[#586e75] transition-colors mb-6"
        >
            <ArrowLeft size={20} class="mr-2" />
            返回列表
        </a>

        <!-- Tab Navigation -->
        <div class="flex space-x-2 mb-6">
            {#each tabs as tab}
                <button
                    onclick={() => (selectedType = tab.id)}
                    class="px-5 py-2 rounded-lg text-sm font-medium transition-colors {selectedType ===
                    tab.id
                        ? 'bg-[#2c5282] text-white shadow-sm'
                        : 'bg-[#eee8d5] text-[#657b83] hover:bg-[#ddd8c5]'}"
                >
                    {tab.label}
                </button>
            {/each}
        </div>

        <!-- Dynamic Form -->
        {#if selectedType === "employee"}
            <EmployeeReimbursementForm
                jwt={jwt ?? ""}
                onSubmit={handleSubmit}
            />
        {:else if selectedType === "vendor"}
            <VendorPaymentForm
                jwt={jwt ?? ""}
                vendors={vendors ?? []}
                onSubmit={handleSubmit}
            />
        {:else if selectedType === "service"}
            <ServicePaymentForm jwt={jwt ?? ""} onSubmit={handleSubmit} />
        {/if}

        {#if error}
            <div
                class="mt-4 p-4 bg-red-50 border border-red-200 text-red-600 rounded-lg text-sm"
            >
                {error}
            </div>
        {/if}
    </div>
</div>
