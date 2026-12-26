// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearHistoryData extends TeaModel {
    // 符合条件的记录总数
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
    @NameInMap("current")
    @Validation(required = true)
    public String current;

    // 每页条数
    /**
     * <strong>example:</strong>
     * <p>10</p>
     */
    @NameInMap("page_size")
    @Validation(required = true)
    public String pageSize;

    // 设备佩戴历史记录列表
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<BadgeWearHistoryItem> items;

    public static BadgeWearHistoryData build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearHistoryData self = new BadgeWearHistoryData();
        return TeaModel.build(map, self);
    }

    public BadgeWearHistoryData setTotal(String total) {
        this.total = total;
        return this;
    }
    public String getTotal() {
        return this.total;
    }

    public BadgeWearHistoryData setCurrent(String current) {
        this.current = current;
        return this;
    }
    public String getCurrent() {
        return this.current;
    }

    public BadgeWearHistoryData setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

    public BadgeWearHistoryData setItems(java.util.List<BadgeWearHistoryItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<BadgeWearHistoryItem> getItems() {
        return this.items;
    }

}
