// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 可信存证存证地点信息
    public class Location : TeaModel {
        // 所在城市
        /// <summary>
        /// <b>Example:</b>
        /// <para>杭州</para>
        /// </summary>
        [NameInMap("city")]
        [Validation(Required=false)]
        public string City { get; set; }

        // 使用设备的IMEI号
        /// <summary>
        /// <b>Example:</b>
        /// <para>359426002899056</para>
        /// </summary>
        [NameInMap("imei")]
        [Validation(Required=false)]
        public string Imei { get; set; }

        // 使用设备的IMSI号
        /// <summary>
        /// <b>Example:</b>
        /// <para>460001357924680</para>
        /// </summary>
        [NameInMap("imsi")]
        [Validation(Required=false)]
        public string Imsi { get; set; }

        // 使用设备的IP地址
        /// <summary>
        /// <b>Example:</b>
        /// <para>0.0.0.0</para>
        /// </summary>
        [NameInMap("ip")]
        [Validation(Required=false)]
        public string Ip { get; set; }

        // 纬度
        /// <summary>
        /// <b>Example:</b>
        /// <para>66.33</para>
        /// </summary>
        [NameInMap("latitude")]
        [Validation(Required=false)]
        public string Latitude { get; set; }

        // 经度
        /// <summary>
        /// <b>Example:</b>
        /// <para>23.26</para>
        /// </summary>
        [NameInMap("longitude")]
        [Validation(Required=false)]
        public string Longitude { get; set; }

        // 使用设备的Wi-Fi物理地址
        /// <summary>
        /// <b>Example:</b>
        /// <para>00-01-6C-06-A6-29</para>
        /// </summary>
        [NameInMap("mac_addr")]
        [Validation(Required=false)]
        public string MacAddr { get; set; }

        // 扩展属性
        /// <summary>
        /// <b>Example:</b>
        /// <para>{&quot;key&quot;:&quot;value&quot;}</para>
        /// </summary>
        [NameInMap("properties")]
        [Validation(Required=false)]
        public string Properties { get; set; }

    }

}
