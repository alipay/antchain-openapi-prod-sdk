// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ak_195dff03d395462ea294bafdba69df3f.models;

import com.aliyun.tea.*;

public class ApplicationInfo extends TeaModel {
    // 应用场景
    // MINI_APP 小程序
    // APP 自有app
    // ALL 两种都有
    /**
     * <strong>example:</strong>
     * <p>ALL</p>
     */
    @NameInMap("application_scene")
    public String applicationScene;

    // 小程序id
    /**
     * <strong>example:</strong>
     * <p>小程序id</p>
     */
    @NameInMap("tiny_app_id")
    public String tinyAppId;

    // 小程序名称
    /**
     * <strong>example:</strong>
     * <p>xx小程序</p>
     */
    @NameInMap("site_name")
    public String siteName;

    // 网站地址（pay_channel=ALIPAY必填）
    /**
     * <strong>example:</strong>
     * <p><a href="http://asdasas.com">http://asdasas.com</a></p>
     */
    @NameInMap("sit_url")
    public String sitUrl;

    // 商户名称。（pay_channel=ALIPAY必填）
    // 修改后的商户名称，将同步支付宝代扣签约页面字段展示
    // 
    /**
     * <strong>example:</strong>
     * <p>xx商户</p>
     */
    @NameInMap("merchant_name")
    public String merchantName;

    // 商户服务名称。（pay_channel=ALIPAY必填）
    // 修改后的商户服务名称，将同步支付宝代扣签约页面字段展示
    /**
     * <strong>example:</strong>
     * <p>xx商户服务</p>
     */
    @NameInMap("merchant_service_name")
    public String merchantServiceName;

    // 商户服务描述。（pay_channel=ALIPAY必填）
    // 修改后的商户服务描述，将同步支付宝代扣签约页面字段展示
    /**
     * <strong>example:</strong>
     * <p>xx服务描述</p>
     */
    @NameInMap("merchant_service_desc")
    public String merchantServiceDesc;

    // 站点信息
    @NameInMap("site_info")
    public java.util.List<SiteInfo> siteInfo;

    // 应用市场
    // 当application_scene=APP且是京东进件，该字段必填
    /**
     * <strong>example:</strong>
     * <p>应用市场</p>
     */
    @NameInMap("app_store")
    public String appStore;

    public static ApplicationInfo build(java.util.Map<String, ?> map) throws Exception {
        ApplicationInfo self = new ApplicationInfo();
        return TeaModel.build(map, self);
    }

    public ApplicationInfo setApplicationScene(String applicationScene) {
        this.applicationScene = applicationScene;
        return this;
    }
    public String getApplicationScene() {
        return this.applicationScene;
    }

    public ApplicationInfo setTinyAppId(String tinyAppId) {
        this.tinyAppId = tinyAppId;
        return this;
    }
    public String getTinyAppId() {
        return this.tinyAppId;
    }

    public ApplicationInfo setSiteName(String siteName) {
        this.siteName = siteName;
        return this;
    }
    public String getSiteName() {
        return this.siteName;
    }

    public ApplicationInfo setSitUrl(String sitUrl) {
        this.sitUrl = sitUrl;
        return this;
    }
    public String getSitUrl() {
        return this.sitUrl;
    }

    public ApplicationInfo setMerchantName(String merchantName) {
        this.merchantName = merchantName;
        return this;
    }
    public String getMerchantName() {
        return this.merchantName;
    }

    public ApplicationInfo setMerchantServiceName(String merchantServiceName) {
        this.merchantServiceName = merchantServiceName;
        return this;
    }
    public String getMerchantServiceName() {
        return this.merchantServiceName;
    }

    public ApplicationInfo setMerchantServiceDesc(String merchantServiceDesc) {
        this.merchantServiceDesc = merchantServiceDesc;
        return this;
    }
    public String getMerchantServiceDesc() {
        return this.merchantServiceDesc;
    }

    public ApplicationInfo setSiteInfo(java.util.List<SiteInfo> siteInfo) {
        this.siteInfo = siteInfo;
        return this;
    }
    public java.util.List<SiteInfo> getSiteInfo() {
        return this.siteInfo;
    }

    public ApplicationInfo setAppStore(String appStore) {
        this.appStore = appStore;
        return this;
    }
    public String getAppStore() {
        return this.appStore;
    }

}
