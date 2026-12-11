// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class QueryDiscountActivityResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    // 折扣活动主键，用于定位活动。
    @NameInMap("activity_id")
    public Long activityId;

    // 活动记录的创建人账号，例如 394085。
    @NameInMap("creator")
    public String creator;

    // 活动有效开始时间，Unix 毫秒时间戳。
    @NameInMap("start_time")
    @Validation(pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String startTime;

    // 活动有效结束时间，Unix 毫秒时间戳。
    @NameInMap("end_time")
    @Validation(pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String endTime;

    // 该活动中符合请求的折扣明细。规格折扣按命中的规则组返回。
    @NameInMap("discounts")
    public java.util.List<ModelDiscountItemVO> discounts;

    public static QueryDiscountActivityResponse build(java.util.Map<String, ?> map) throws Exception {
        QueryDiscountActivityResponse self = new QueryDiscountActivityResponse();
        return TeaModel.build(map, self);
    }

    public QueryDiscountActivityResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public QueryDiscountActivityResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public QueryDiscountActivityResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public QueryDiscountActivityResponse setActivityId(Long activityId) {
        this.activityId = activityId;
        return this;
    }
    public Long getActivityId() {
        return this.activityId;
    }

    public QueryDiscountActivityResponse setCreator(String creator) {
        this.creator = creator;
        return this;
    }
    public String getCreator() {
        return this.creator;
    }

    public QueryDiscountActivityResponse setStartTime(String startTime) {
        this.startTime = startTime;
        return this;
    }
    public String getStartTime() {
        return this.startTime;
    }

    public QueryDiscountActivityResponse setEndTime(String endTime) {
        this.endTime = endTime;
        return this;
    }
    public String getEndTime() {
        return this.endTime;
    }

    public QueryDiscountActivityResponse setDiscounts(java.util.List<ModelDiscountItemVO> discounts) {
        this.discounts = discounts;
        return this;
    }
    public java.util.List<ModelDiscountItemVO> getDiscounts() {
        return this.discounts;
    }

}
