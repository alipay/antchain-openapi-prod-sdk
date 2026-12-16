// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class OrderSyncResult extends TeaModel {
    // 订单总数
    /**
     * <strong>example:</strong>
     * <p>20</p>
     */
    @NameInMap("total_count")
    @Validation(required = true)
    public Long totalCount;

    // 成功数量
    /**
     * <strong>example:</strong>
     * <p>12</p>
     */
    @NameInMap("success_count")
    @Validation(required = true)
    public Long successCount;

    // 失败数量
    /**
     * <strong>example:</strong>
     * <p>8</p>
     */
    @NameInMap("fail_count")
    public Long failCount;

    // 失败订单列表
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("fail_list")
    public java.util.List<FailOrderDetail> failList;

    public static OrderSyncResult build(java.util.Map<String, ?> map) throws Exception {
        OrderSyncResult self = new OrderSyncResult();
        return TeaModel.build(map, self);
    }

    public OrderSyncResult setTotalCount(Long totalCount) {
        this.totalCount = totalCount;
        return this;
    }
    public Long getTotalCount() {
        return this.totalCount;
    }

    public OrderSyncResult setSuccessCount(Long successCount) {
        this.successCount = successCount;
        return this;
    }
    public Long getSuccessCount() {
        return this.successCount;
    }

    public OrderSyncResult setFailCount(Long failCount) {
        this.failCount = failCount;
        return this;
    }
    public Long getFailCount() {
        return this.failCount;
    }

    public OrderSyncResult setFailList(java.util.List<FailOrderDetail> failList) {
        this.failList = failList;
        return this;
    }
    public java.util.List<FailOrderDetail> getFailList() {
        return this.failList;
    }

}
