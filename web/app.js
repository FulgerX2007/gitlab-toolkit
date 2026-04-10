document.addEventListener("DOMContentLoaded", () => {
    const repoInfo = document.getElementById("repo-info");
    const errorBanner = document.getElementById("error-banner");
    const modalOverlay = document.getElementById("modal-overlay");
    const modalBody = document.getElementById("modal-body");
    const modalConfirm = document.getElementById("modal-confirm");
    const modalCancel = document.getElementById("modal-cancel");

    function escapeHtml(text) {
        const div = document.createElement("div");
        div.textContent = text;
        return div.innerHTML;
    }

    function formatSize(bytes) {
        if (bytes === 0) return "0 B";
        const units = ["B", "KB", "MB", "GB"];
        const i = Math.floor(Math.log(bytes) / Math.log(1024));
        return (bytes / Math.pow(1024, i)).toFixed(i > 0 ? 1 : 0) + " " + units[i];
    }

    function daysAgo(dateStr) {
        const date = new Date(dateStr);
        const now = new Date();
        return Math.floor((now - date) / (1000 * 60 * 60 * 24));
    }

    function showError(msg) {
        errorBanner.textContent = "Error: " + msg;
        errorBanner.style.display = "block";
    }

    function hideError() {
        errorBanner.style.display = "none";
    }

    function showModal(bodyHtml, onConfirm) {
        modalBody.innerHTML = bodyHtml;
        modalConfirm.style.display = "";
        modalConfirm.disabled = false;
        modalCancel.textContent = "Cancel";
        modalOverlay.classList.add("active");

        const confirmHandler = async () => {
            modalConfirm.removeEventListener("click", confirmHandler);
            await onConfirm();
        };
        modalConfirm.addEventListener("click", confirmHandler);
    }

    function showModalClose(onClose) {
        modalConfirm.style.display = "none";
        modalCancel.textContent = "Close";

        modalCancel.addEventListener("click", function handler() {
            modalCancel.removeEventListener("click", handler);
            modalOverlay.classList.remove("active");
            if (onClose) onClose();
        }, {once: true});
    }

    function streamDelete(url, body, renderLine, onDone) {
        modalConfirm.style.display = "none";
        modalBody.innerHTML =
            '<h3>Deleting...</h3>' +
            '<div class="progress-bar-container"><div class="progress-bar" id="progress-bar"></div></div>' +
            '<div class="progress-text" id="progress-text">0 / ?</div>' +
            '<div class="results-list" id="stream-results"></div>';

        const progressBar = document.getElementById("progress-bar");
        const progressText = document.getElementById("progress-text");
        const streamResults = document.getElementById("stream-results");

        fetch(url, {
            method: "DELETE",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify(body)
        }).then(resp => {
            const reader = resp.body.getReader();
            const decoder = new TextDecoder();
            let buffer = "";

            function read() {
                reader.read().then(({done, value}) => {
                    if (done) {
                        showModalClose(onDone);
                        return;
                    }

                    buffer += decoder.decode(value, {stream: true});
                    const lines = buffer.split("\n");
                    buffer = lines.pop();

                    for (const line of lines) {
                        if (!line.startsWith("data: ")) continue;
                        const json = line.slice(6);
                        let event;
                        try { event = JSON.parse(json); } catch { continue; }

                        if (event.done) {
                            showModalClose(onDone);
                            return;
                        }

                        const pct = Math.round((event.index / event.total) * 100);
                        progressBar.style.width = pct + "%";
                        progressText.textContent = event.index + " / " + event.total;

                        streamResults.innerHTML += renderLine(event.result);
                        streamResults.scrollTop = streamResults.scrollHeight;
                    }

                    read();
                });
            }
            read();
        }).catch(err => {
            modalBody.innerHTML = "<h3>Error</h3><p>" + escapeHtml(err.message) + "</p>";
            showModalClose(onDone);
        });
    }

    modalCancel.addEventListener("click", () => {
        modalOverlay.classList.remove("active");
    });

    modalOverlay.addEventListener("click", (e) => {
        if (e.target === modalOverlay) modalOverlay.classList.remove("active");
    });

    // ========== Tab Switching ==========

    document.querySelectorAll(".tab").forEach(tab => {
        tab.addEventListener("click", () => {
            document.querySelectorAll(".tab").forEach(t => t.classList.remove("active"));
            document.querySelectorAll(".tab-content").forEach(c => c.classList.remove("active"));
            tab.classList.add("active");
            document.getElementById("tab-" + tab.dataset.tab).classList.add("active");
        });
    });

    // ========== Tags Tab ==========

    const tagsFilter = document.getElementById("tags-filter");
    const tagsSelectAll = document.getElementById("tags-select-all");
    const tagsSelectedCount = document.getElementById("tags-selected-count");
    const tagsList = document.getElementById("tags-list");
    const tagsDeleteBtn = document.getElementById("tags-delete-btn");
    const tagsRefreshBtn = document.getElementById("tags-refresh-btn");

    let tags = [];
    let tagsSelected = new Set();

    async function loadTags() {
        tagsList.innerHTML = '<div class="loading">Loading tags...</div>';
        hideError();
        tagsSelected.clear();
        updateTagsUI();

        try {
            const resp = await fetch("/api/tags");
            if (!resp.ok) throw new Error(await resp.text());
            const data = await resp.json();
            tags = data.tags || [];
            repoInfo.textContent = data.project + " @ " + data.host;
            renderTags();
        } catch (err) {
            tagsList.innerHTML = "";
            showError(err.message);
        }
    }

    function getFilteredTags() {
        const filter = tagsFilter.value.toLowerCase();
        if (!filter) return tags;
        return tags.filter(t => t.name.toLowerCase().includes(filter));
    }

    function renderTags() {
        const filtered = getFilteredTags();
        tagsList.innerHTML = "";

        if (filtered.length === 0) {
            tagsList.innerHTML = '<div class="empty-state">No tags found</div>';
            updateTagsUI();
            return;
        }

        filtered.forEach(tag => {
            const div = document.createElement("div");
            div.className = "item-row";

            const cb = document.createElement("input");
            cb.type = "checkbox";
            cb.checked = tagsSelected.has(tag.name);
            cb.addEventListener("change", () => {
                if (cb.checked) tagsSelected.add(tag.name);
                else tagsSelected.delete(tag.name);
                updateTagsUI();
            });

            const name = document.createElement("span");
            name.className = "col-name";
            name.textContent = tag.name;

            const date = document.createElement("span");
            date.className = "col-date";
            date.textContent = tag.date ? new Date(tag.date).toLocaleDateString() : "";

            const badges = document.createElement("span");
            badges.className = "col-badges";
            if (tag.local) {
                const b = document.createElement("span");
                b.className = "badge badge-local";
                b.textContent = "LOCAL";
                badges.appendChild(b);
                badges.appendChild(document.createTextNode(" "));
            }
            if (tag.remote) {
                const b = document.createElement("span");
                b.className = "badge badge-remote";
                b.textContent = "REMOTE";
                badges.appendChild(b);
            }

            div.appendChild(cb);
            div.appendChild(name);
            div.appendChild(date);
            div.appendChild(badges);
            tagsList.appendChild(div);
        });

        updateTagsUI();
    }

    function updateTagsUI() {
        tagsSelectedCount.textContent = "Selected: " + tagsSelected.size;
        tagsDeleteBtn.textContent = "Delete Selected (" + tagsSelected.size + ")";
        tagsDeleteBtn.disabled = tagsSelected.size === 0;

        const filtered = getFilteredTags();
        tagsSelectAll.checked = filtered.length > 0 && filtered.every(t => tagsSelected.has(t.name));
    }

    tagsFilter.addEventListener("input", renderTags);

    tagsSelectAll.addEventListener("change", () => {
        const filtered = getFilteredTags();
        if (tagsSelectAll.checked) filtered.forEach(t => tagsSelected.add(t.name));
        else filtered.forEach(t => tagsSelected.delete(t.name));
        renderTags();
    });

    tagsDeleteBtn.addEventListener("click", () => {
        const scope = document.querySelector('input[name="tags-scope"]:checked').value;
        const tagNames = Array.from(tagsSelected);
        const scopeLabel = scope === "both" ? "local + remote" : scope;

        showModal(
            "<h3>Confirm Deletion</h3>" +
            "<p>Delete <strong>" + tagNames.length + "</strong> tag(s) — scope: <strong>" + scopeLabel + "</strong></p>" +
            "<ul>" + tagNames.map(n => "<li>" + escapeHtml(n) + "</li>").join("") + "</ul>",
            () => {
                streamDelete(
                    "/api/tags",
                    {tags: tagNames, scope: scope},
                    (r) => {
                        let parts = [];
                        if (scope === "local" || scope === "both") {
                            if (r.local && r.local.deleted) parts.push('<span class="result-ok">local: deleted</span>');
                            else if (r.local && r.local.error) parts.push('<span class="result-fail">local: ' + escapeHtml(r.local.error) + '</span>');
                        }
                        if (scope === "remote" || scope === "both") {
                            if (r.remote && r.remote.deleted) parts.push('<span class="result-ok">remote: deleted</span>');
                            else if (r.remote && r.remote.error) parts.push('<span class="result-fail">remote: ' + escapeHtml(r.remote.error) + '</span>');
                        }
                        return "<div><strong>" + escapeHtml(r.name) + "</strong> — " + parts.join(", ") + "</div>";
                    },
                    loadTags
                );
            }
        );
    });

    tagsRefreshBtn.addEventListener("click", loadTags);

    // ========== Artifacts Tab ==========

    const artifactsFilter = document.getElementById("artifacts-filter");
    const artifactsAgeFilter = document.getElementById("artifacts-age-filter");
    const artifactsSelectAll = document.getElementById("artifacts-select-all");
    const artifactsSelectedCount = document.getElementById("artifacts-selected-count");
    const artifactsTotalSize = document.getElementById("artifacts-total-size");
    const artifactsSelectedSize = document.getElementById("artifacts-selected-size");
    const artifactsList = document.getElementById("artifacts-list");
    const artifactsDeleteBtn = document.getElementById("artifacts-delete-btn");
    const artifactsSelectOldBtn = document.getElementById("artifacts-select-old-btn");
    const artifactsRefreshBtn = document.getElementById("artifacts-refresh-btn");
    const artifactsPrevBtn = document.getElementById("artifacts-prev-btn");
    const artifactsNextBtn = document.getElementById("artifacts-next-btn");
    const artifactsPageInfo = document.getElementById("artifacts-page-info");
    const artifactsPerPage = document.getElementById("artifacts-per-page");

    let artifacts = [];
    let artifactsSelected = new Set();
    let artCurrentPage = 1;
    let artTotalPages = 1;
    let artTotalItems = 0;

    async function loadArtifacts(page) {
        if (page === undefined) page = artCurrentPage;
        const perPage = parseInt(artifactsPerPage.value);

        artifactsList.innerHTML = '<div class="loading">Loading artifacts...</div>';
        hideError();

        try {
            const resp = await fetch("/api/artifacts?page=" + page + "&per_page=" + perPage);
            if (!resp.ok) throw new Error(await resp.text());
            const data = await resp.json();
            artifacts = data.artifacts || [];
            artCurrentPage = data.page;
            artTotalPages = data.total_pages;
            artTotalItems = data.total_items;
            repoInfo.textContent = data.project + " @ " + data.host;
            artifactsTotalSize.textContent = "Total: " + formatSize(data.total_size) + " (" + artTotalItems + " jobs)";
            renderArtifacts();
            updateArtifactsPagination();
        } catch (err) {
            artifactsList.innerHTML = "";
            showError(err.message);
        }
    }

    function getFilteredArtifacts() {
        const text = artifactsFilter.value.toLowerCase();
        const ageDays = parseInt(artifactsAgeFilter.value) || 0;

        return artifacts.filter(a => {
            if (text && !a.job_name.toLowerCase().includes(text) && !a.ref.toLowerCase().includes(text)) return false;
            if (ageDays > 0 && daysAgo(a.created_at) < ageDays) return false;
            return true;
        });
    }

    function renderArtifacts() {
        const filtered = getFilteredArtifacts();
        artifactsList.innerHTML = "";

        if (filtered.length === 0) {
            artifactsList.innerHTML = '<div class="empty-state">No artifacts found</div>';
            updateArtifactsUI();
            return;
        }

        filtered.forEach(a => {
            const div = document.createElement("div");
            div.className = "item-row";

            const cb = document.createElement("input");
            cb.type = "checkbox";
            cb.checked = artifactsSelected.has(a.job_id);
            cb.addEventListener("change", () => {
                if (cb.checked) artifactsSelected.add(a.job_id);
                else artifactsSelected.delete(a.job_id);
                updateArtifactsUI();
            });

            const name = document.createElement("span");
            name.className = "col-name";
            name.textContent = a.job_name;

            const pipeline = document.createElement("span");
            pipeline.className = "col-meta";
            pipeline.textContent = "#" + a.pipeline_id;

            const branch = document.createElement("span");
            branch.className = "col-branch";
            branch.textContent = a.ref;
            branch.title = a.ref;

            const size = document.createElement("span");
            size.className = "col-size";
            size.textContent = formatSize(a.size);

            const date = document.createElement("span");
            date.className = "col-date";
            date.textContent = new Date(a.created_at).toLocaleDateString();

            div.appendChild(cb);
            div.appendChild(name);
            div.appendChild(pipeline);
            div.appendChild(branch);
            div.appendChild(size);
            div.appendChild(date);
            artifactsList.appendChild(div);
        });

        updateArtifactsUI();
    }

    function getArtifactsSelectedSize() {
        let total = 0;
        artifacts.forEach(a => {
            if (artifactsSelected.has(a.job_id)) total += a.size;
        });
        return total;
    }

    function updateArtifactsUI() {
        artifactsSelectedCount.textContent = "Selected: " + artifactsSelected.size;
        artifactsSelectedSize.textContent = "Free: " + formatSize(getArtifactsSelectedSize());
        artifactsDeleteBtn.textContent = "Delete Selected (" + artifactsSelected.size + ")";
        artifactsDeleteBtn.disabled = artifactsSelected.size === 0;

        const filtered = getFilteredArtifacts();
        artifactsSelectAll.checked = filtered.length > 0 && filtered.every(a => artifactsSelected.has(a.job_id));
    }

    function updateArtifactsPagination() {
        artifactsPageInfo.textContent = "Page " + artCurrentPage + " / " + Math.max(artTotalPages, 1);
        artifactsPrevBtn.disabled = artCurrentPage <= 1;
        artifactsNextBtn.disabled = artCurrentPage >= artTotalPages;
    }

    artifactsFilter.addEventListener("input", renderArtifacts);
    artifactsAgeFilter.addEventListener("change", renderArtifacts);

    artifactsPrevBtn.addEventListener("click", () => {
        if (artCurrentPage > 1) loadArtifacts(artCurrentPage - 1);
    });
    artifactsNextBtn.addEventListener("click", () => {
        if (artCurrentPage < artTotalPages) loadArtifacts(artCurrentPage + 1);
    });
    artifactsPerPage.addEventListener("change", () => loadArtifacts(1));

    artifactsSelectAll.addEventListener("change", () => {
        const filtered = getFilteredArtifacts();
        if (artifactsSelectAll.checked) filtered.forEach(a => artifactsSelected.add(a.job_id));
        else filtered.forEach(a => artifactsSelected.delete(a.job_id));
        renderArtifacts();
    });

    artifactsSelectOldBtn.addEventListener("click", () => {
        artifacts.forEach(a => {
            if (daysAgo(a.created_at) >= 30) artifactsSelected.add(a.job_id);
        });
        renderArtifacts();
    });

    artifactsDeleteBtn.addEventListener("click", () => {
        const selectedArtifacts = artifacts.filter(a => artifactsSelected.has(a.job_id));
        const totalFree = formatSize(getArtifactsSelectedSize());

        showModal(
            "<h3>Confirm Deletion</h3>" +
            "<p>Delete artifacts from <strong>" + selectedArtifacts.length +
            "</strong> job(s) — freeing <strong>" + totalFree + "</strong></p>" +
            "<ul>" + selectedArtifacts.map(a =>
                "<li>" + escapeHtml(a.job_name) + " #" + a.pipeline_id + " (" + formatSize(a.size) + ")</li>"
            ).join("") + "</ul>",
            () => {
                streamDelete(
                    "/api/artifacts",
                    {job_ids: Array.from(artifactsSelected)},
                    (r) => {
                        const job = artifacts.find(a => a.job_id === r.job_id);
                        const label = job ? job.job_name + " #" + job.pipeline_id : "Job " + r.job_id;
                        const status = r.status ? " (" + escapeHtml(r.status) + ")" : "";
                        if (r.deleted) {
                            return '<div><span class="result-ok">&#10004;</span> ' + escapeHtml(label) + status + "</div>";
                        }
                        return '<div><span class="result-fail">&#10008;</span> ' + escapeHtml(label) + " — " + escapeHtml(r.error) + "</div>";
                    },
                    () => {
                        artifactsSelected.clear();
                        loadArtifacts(artCurrentPage);
                    }
                );
            }
        );
    });

    artifactsRefreshBtn.addEventListener("click", () => loadArtifacts(artCurrentPage));

    // ========== Init ==========

    loadTags();
    loadArtifacts(1);
});
