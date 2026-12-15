// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.trade.models;

import com.aliyun.tea.*;

public class RenewTask extends TeaModel {
    // 续费任务 ID
    /**
     * <strong>example:</strong>
     * <p>20261207000001</p>
     */
    @NameInMap("task_no")
    @Validation(required = true)
    public String taskNo;

    // 实例 ID
    /**
     * <strong>example:</strong>
     * <p>A0DTMAFM01237870MCKEATOG1ZXEMOERC79</p>
     */
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 原始订单 ID
    /**
     * <strong>example:</strong>
     * <p>2026062713372800001716150192</p>
     */
    @NameInMap("origin_order_id")
    @Validation(required = true)
    public String originOrderId;

    // 产品码
    /**
     * <strong>example:</strong>
     * <p>EONEFM01239061</p>
     */
    @NameInMap("product_code")
    @Validation(required = true)
    public String productCode;

    // 商品码（ou 独立）
    /**
     * <strong>example:</strong>
     * <p>EONEFSZ0S01410777</p>
     */
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 续费单位
    /**
     * <strong>example:</strong>
     * <p>MONTH</p>
     */
    @NameInMap("renew_unit")
    @Validation(required = true)
    public String renewUnit;

    // 续费周期
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("renew_cycle")
    @Validation(required = true)
    public Long renewCycle;

    // 续费期次
    /**
     * <strong>example:</strong>
     * <p>3</p>
     */
    @NameInMap("period_seq")
    @Validation(required = true)
    public Long periodSeq;

    // 周期起始时间（GMT+8）
    /**
     * <strong>example:</strong>
     * <p>2026-12-01 00:00:00</p>
     */
    @NameInMap("period_start")
    @Validation(required = true)
    public String periodStart;

    // 周期截止时间（GMT+8）
    /**
     * <strong>example:</strong>
     * <p>2027-01-01 00:00:00</p>
     */
    @NameInMap("period_end")
    @Validation(required = true)
    public String periodEnd;

    // 预期下次触发时间
    /**
     * <strong>example:</strong>
     * <p>2026-12-29 00:00:00</p>
     */
    @NameInMap("next_trigger_time")
    @Validation(required = true)
    public String nextTriggerTime;

    // 任务状态
    /**
     * <strong>example:</strong>
     * <p>CREATED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 任务状态描述
    /**
     * <strong>example:</strong>
     * <p>任务已创建</p>
     */
    @NameInMap("status_desc")
    public String statusDesc;

    // 任务失败次数
    /**
     * <strong>example:</strong>
     * <p>0</p>
     */
    @NameInMap("fail_num")
    @Validation(required = true)
    public Long failNum;

    // 最近一次失败原因
    /**
     * <strong>example:</strong>
     * <p>&quot;&quot;</p>
     */
    @NameInMap("last_fail_reason")
    public String lastFailReason;

    // 自动续费订单号 ID
    /**
     * <strong>example:</strong>
     * <p>2026072713372800001716150192</p>
     */
    @NameInMap("renew_order_no")
    public String renewOrderNo;

    public static RenewTask build(java.util.Map<String, ?> map) throws Exception {
        RenewTask self = new RenewTask();
        return TeaModel.build(map, self);
    }

    public RenewTask setTaskNo(String taskNo) {
        this.taskNo = taskNo;
        return this;
    }
    public String getTaskNo() {
        return this.taskNo;
    }

    public RenewTask setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public RenewTask setOriginOrderId(String originOrderId) {
        this.originOrderId = originOrderId;
        return this;
    }
    public String getOriginOrderId() {
        return this.originOrderId;
    }

    public RenewTask setProductCode(String productCode) {
        this.productCode = productCode;
        return this;
    }
    public String getProductCode() {
        return this.productCode;
    }

    public RenewTask setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public RenewTask setRenewUnit(String renewUnit) {
        this.renewUnit = renewUnit;
        return this;
    }
    public String getRenewUnit() {
        return this.renewUnit;
    }

    public RenewTask setRenewCycle(Long renewCycle) {
        this.renewCycle = renewCycle;
        return this;
    }
    public Long getRenewCycle() {
        return this.renewCycle;
    }

    public RenewTask setPeriodSeq(Long periodSeq) {
        this.periodSeq = periodSeq;
        return this;
    }
    public Long getPeriodSeq() {
        return this.periodSeq;
    }

    public RenewTask setPeriodStart(String periodStart) {
        this.periodStart = periodStart;
        return this;
    }
    public String getPeriodStart() {
        return this.periodStart;
    }

    public RenewTask setPeriodEnd(String periodEnd) {
        this.periodEnd = periodEnd;
        return this;
    }
    public String getPeriodEnd() {
        return this.periodEnd;
    }

    public RenewTask setNextTriggerTime(String nextTriggerTime) {
        this.nextTriggerTime = nextTriggerTime;
        return this;
    }
    public String getNextTriggerTime() {
        return this.nextTriggerTime;
    }

    public RenewTask setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public RenewTask setStatusDesc(String statusDesc) {
        this.statusDesc = statusDesc;
        return this;
    }
    public String getStatusDesc() {
        return this.statusDesc;
    }

    public RenewTask setFailNum(Long failNum) {
        this.failNum = failNum;
        return this;
    }
    public Long getFailNum() {
        return this.failNum;
    }

    public RenewTask setLastFailReason(String lastFailReason) {
        this.lastFailReason = lastFailReason;
        return this;
    }
    public String getLastFailReason() {
        return this.lastFailReason;
    }

    public RenewTask setRenewOrderNo(String renewOrderNo) {
        this.renewOrderNo = renewOrderNo;
        return this;
    }
    public String getRenewOrderNo() {
        return this.renewOrderNo;
    }

}
