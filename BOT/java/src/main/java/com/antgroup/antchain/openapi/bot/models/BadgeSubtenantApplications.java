// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantApplications extends TeaModel {
    // IoT Center 应用开通步骤结果。
    /**
     * <strong>example:</strong>
     * <p>ENABLED</p>
     */
    @NameInMap("iot_center")
    public String iotCenter;

    public static BadgeSubtenantApplications build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantApplications self = new BadgeSubtenantApplications();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantApplications setIotCenter(String iotCenter) {
        this.iotCenter = iotCenter;
        return this;
    }
    public String getIotCenter() {
        return this.iotCenter;
    }

}
