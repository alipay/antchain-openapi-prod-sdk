// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantMemberCandidatesData extends TeaModel {
    // IAM 原始计数
    /**
     * <strong>example:</strong>
     * <p>20</p>
     */
    @NameInMap("total")
    @Validation(required = true)
    public String total;

    // 当前页码
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("page")
    @Validation(required = true)
    public String page;

    // 每页数量
    /**
     * <strong>example:</strong>
     * <p>20</p>
     */
    @NameInMap("page_size")
    @Validation(required = true)
    public String pageSize;

    // 当前页 NORMAL 成员候选列表，返回条数可能少于 page_size
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<BadgeSubtenantMemberCandidate> items;

    public static BadgeSubtenantMemberCandidatesData build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantMemberCandidatesData self = new BadgeSubtenantMemberCandidatesData();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantMemberCandidatesData setTotal(String total) {
        this.total = total;
        return this;
    }
    public String getTotal() {
        return this.total;
    }

    public BadgeSubtenantMemberCandidatesData setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public BadgeSubtenantMemberCandidatesData setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

    public BadgeSubtenantMemberCandidatesData setItems(java.util.List<BadgeSubtenantMemberCandidate> items) {
        this.items = items;
        return this;
    }
    public java.util.List<BadgeSubtenantMemberCandidate> getItems() {
        return this.items;
    }

}
