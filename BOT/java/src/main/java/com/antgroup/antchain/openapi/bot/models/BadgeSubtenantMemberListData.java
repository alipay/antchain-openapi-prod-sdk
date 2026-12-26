// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantMemberListData extends TeaModel {
    // UC 成员列表
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<BadgeSubtenantMemberListItem> items;

    // 匹配成员总数
    /**
     * <strong>example:</strong>
     * <p>1</p>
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

    // 每页条数
    /**
     * <strong>example:</strong>
     * <p>20</p>
     */
    @NameInMap("page_size")
    @Validation(required = true)
    public String pageSize;

    public static BadgeSubtenantMemberListData build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantMemberListData self = new BadgeSubtenantMemberListData();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantMemberListData setItems(java.util.List<BadgeSubtenantMemberListItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<BadgeSubtenantMemberListItem> getItems() {
        return this.items;
    }

    public BadgeSubtenantMemberListData setTotal(String total) {
        this.total = total;
        return this;
    }
    public String getTotal() {
        return this.total;
    }

    public BadgeSubtenantMemberListData setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public BadgeSubtenantMemberListData setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}
