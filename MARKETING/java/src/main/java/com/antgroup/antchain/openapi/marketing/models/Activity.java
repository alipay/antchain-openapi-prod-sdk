// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class Activity extends TeaModel {
    // activity_id
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("activity_id")
    @Validation(required = true)
    public Long activityId;

    // creator
    /**
     * <strong>example:</strong>
     * <p>creator</p>
     */
    @NameInMap("creator")
    @Validation(required = true)
    public String creator;

    // end_time
    /**
     * <strong>example:</strong>
     * <p>1798646400000</p>
     */
    @NameInMap("end_time")
    @Validation(required = true, pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String endTime;

    // start_time
    /**
     * <strong>example:</strong>
     * <p>1796659200000</p>
     */
    @NameInMap("start_time")
    @Validation(required = true, pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String startTime;

    // ModelDiscountItemVO
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("discounts")
    @Validation(required = true)
    public java.util.List<ModelDiscountItemVO> discounts;

    public static Activity build(java.util.Map<String, ?> map) throws Exception {
        Activity self = new Activity();
        return TeaModel.build(map, self);
    }

    public Activity setActivityId(Long activityId) {
        this.activityId = activityId;
        return this;
    }
    public Long getActivityId() {
        return this.activityId;
    }

    public Activity setCreator(String creator) {
        this.creator = creator;
        return this;
    }
    public String getCreator() {
        return this.creator;
    }

    public Activity setEndTime(String endTime) {
        this.endTime = endTime;
        return this;
    }
    public String getEndTime() {
        return this.endTime;
    }

    public Activity setStartTime(String startTime) {
        this.startTime = startTime;
        return this;
    }
    public String getStartTime() {
        return this.startTime;
    }

    public Activity setDiscounts(java.util.List<ModelDiscountItemVO> discounts) {
        this.discounts = discounts;
        return this;
    }
    public java.util.List<ModelDiscountItemVO> getDiscounts() {
        return this.discounts;
    }

}
