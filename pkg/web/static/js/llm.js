// Fetch model info from the slug
export async function fetchModelInfo(slug) {
    try {
        const response = await fetch(`/v1/providers/llms?slug=${slug}`, {
            method: "GET",
            headers: {
                "Content-Type": "application/json",
            },
        });
        if (!response.ok) {
            throw new Error("Network response was not ok");
        }
        return await response.json();
    } catch (error) {
        console.error("Error fetching model info:", error);
        throw error;
    }
}