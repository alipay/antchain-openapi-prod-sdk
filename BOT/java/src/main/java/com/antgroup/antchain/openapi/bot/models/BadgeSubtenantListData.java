// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantListData extends TeaModel {
    // 直属客户列表
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<BadgeSubtenantListItem> items;

    // 总条数
    /**
     * <strong>example:</strong>
     * <p>10</p>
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

    public static BadgeSubtenantListData build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantListData self = new BadgeSubtenantListData();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantListData setItems(java.util.List<BadgeSubtenantListItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<BadgeSubtenantListItem> getItems() {
        return this.items;
    }

    public BadgeSubtenantListData setTotal(String total) {
        this.total = total;
        return this;
    }
    public String getTotal() {
        return this.total;
    }

    public BadgeSubtenantListData setPage(String page) {
        this.page = page;
        return this;
    }
    public String getPage() {
        return this.page;
    }

    public BadgeSubtenantListData setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

}
