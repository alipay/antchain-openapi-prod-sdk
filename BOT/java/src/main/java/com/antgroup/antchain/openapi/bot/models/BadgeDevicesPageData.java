// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeDevicesPageData extends TeaModel {
    // 返回的每页条数
    /**
     * <strong>example:</strong>
     * <p>10</p>
     */
    @NameInMap("page_size")
    @Validation(required = true)
    public String pageSize;

    // 符合条件的设备总数
    /**
     * <strong>example:</strong>
     * <p>0</p>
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

    // 设备列表
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("items")
    @Validation(required = true)
    public java.util.List<BadgeDevicesPageItem> items;

    public static BadgeDevicesPageData build(java.util.Map<String, ?> map) throws Exception {
        BadgeDevicesPageData self = new BadgeDevicesPageData();
        return TeaModel.build(map, self);
    }

    public BadgeDevicesPageData setPageSize(String pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public String getPageSize() {
        return this.pageSize;
    }

    public BadgeDevicesPageData setTotal(String total) {
        this.total = total;
        return this;
    }
    public String getTotal() {
        return this.total;
    }

    public BadgeDevicesPageData setCurrent(String current) {
        this.current = current;
        return this;
    }
    public String getCurrent() {
        return this.current;
    }

    public BadgeDevicesPageData setItems(java.util.List<BadgeDevicesPageItem> items) {
        this.items = items;
        return this;
    }
    public java.util.List<BadgeDevicesPageItem> getItems() {
        return this.items;
    }

}
