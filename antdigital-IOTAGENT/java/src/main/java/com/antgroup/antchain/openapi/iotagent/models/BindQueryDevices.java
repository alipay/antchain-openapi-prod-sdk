// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class BindQueryDevices extends TeaModel {
    // ""
    /**
     * <strong>example:</strong>
     * <p>&quot;&quot;</p>
     */
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // ""
    /**
     * <strong>example:</strong>
     * <p>&quot;&quot;</p>
     */
    @NameInMap("trust_product_key")
    public String trustProductKey;

    // ""
    /**
     * <strong>example:</strong>
     * <p>&quot;&quot;</p>
     */
    @NameInMap("device_name")
    public String deviceName;

    // ""
    /**
     * <strong>example:</strong>
     * <p>&quot;&quot;</p>
     */
    @NameInMap("binding_version")
    public String bindingVersion;

    public static BindQueryDevices build(java.util.Map<String, ?> map) throws Exception {
        BindQueryDevices self = new BindQueryDevices();
        return TeaModel.build(map, self);
    }

    public BindQueryDevices setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BindQueryDevices setTrustProductKey(String trustProductKey) {
        this.trustProductKey = trustProductKey;
        return this;
    }
    public String getTrustProductKey() {
        return this.trustProductKey;
    }

    public BindQueryDevices setDeviceName(String deviceName) {
        this.deviceName = deviceName;
        return this;
    }
    public String getDeviceName() {
        return this.deviceName;
    }

    public BindQueryDevices setBindingVersion(String bindingVersion) {
        this.bindingVersion = bindingVersion;
        return this;
    }
    public String getBindingVersion() {
        return this.bindingVersion;
    }

}
